# Session P02

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find any code: the working directory holds nothing I can read, so for now I'm going on the facts in your prompt. Before any design, I need to pin down the goal.

**t1:** Where is the app's code? If I can read it, the models, booking flow and time-zone fields will answer a lot of questions so I don't have to ask you. Options: (a) you give me a path, or (b) there's no code available and I work from your prompt. I'd pick (a) if you can.

**t2:** Who is the actor in the feature's story sentence? Options:
- (a) the **clinic owner**, who wants the reminders
- (b) the **patient**, who receives them

I'd pick (a). Your items 6–8 are about staff, managers and rollout, so they read as the clinic's needs, not the patient's.

**t3:** Why do they want reminders? I need a single reason. Options:
- (a) fewer missed appointments (no-shows)
- (b) fewer reminder phone calls by receptionists
- (c) patients arrive prepared

I'd pick (a). If two of these really matter, the second one becomes a separate feature.

With (a) and (a), the sentence would be:

> As a clinic owner, I need each patient sent an SMS reminder before their appointment, so that fewer appointments are missed.

Your items 1–7 then become checks on that capability, and item 8 is how it ships. Answer t2 and t3 with your own picks if mine are wrong.

**t4:** Proposed out-of-scope lines. Please keep or strike each one:
- (a) Patients replying to the SMS, for example to confirm or cancel.
- (b) Reminders by any channel other than SMS (email, push, voice call).
- (c) Clinics writing their own reminder wording.
- (d) Stopping two receptionists from booking the same slot. That's an existing booking problem, separate from reminders.

**t5:** In one sentence, what will be true after this feature ships that isn't true today?

## Turn 1 (owner)

t1: (b) There's no code available; work from my prompt and my answers.
t2: (a) The clinic owner is fine.
t3: (a) Fewer missed appointments.
t4: Keep (a), (b), (c) and (d) as out of scope.
t5: Patients at the clinics switched on automatically get SMS reminders 24 hours before and at 08:00 local time on the day, never twice, matching any moves or cancellations, and managers can see per clinic each day how many were due, sent and failed.

## Turn 2 (session)

Your answer to t5 passes the goal's exit test. Here is the goal as it stands:

> As a clinic owner, I need each patient sent an SMS reminder before their appointment, so that fewer appointments are missed.

Out of scope: patients replying to the SMS; channels other than SMS; clinic-written wording; preventing double booking of a slot.

Now verification: how we'll know it works. These are settled by your prompt or by the project's strategies, so they stand unless you rework one by its number:

t6 (call): The tests that drive the entry points are written in Python, because "It is written in Python with Django and Postgres".
t7 (call): Reminders are sent by a Django management command that does one pass, run every minute by a new worker process, because the session's pick: nothing runs in the background today.
t8 (call): The black-box tests drive the receptionist's booking pages over HTTP and the reminder command, because testing__black-box-integration#enter-through-public-interface.
t9 (call): Postgres and the reminder command run for real and both SMS providers are stubbed, because testing__black-box-integration#real-inside-stub-outside.
t10 (call): Each SMS provider gets consumer-side contract tests covering only the calls and responses our code relies on, because testing__contract#identify-what-you-use.
t11 (call): Both provider adapters pass one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
t12 (call): Which reminder is due at a given instant is unit tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
t13 (call): The black-box tests control the clock, because time-in-tests#how-tests-get-times; not fixed far-off data: reminders unfold as time passes.
t14 (call): That clock is passed in where the program is built, and no shipped setting overrides "now", because time-in-tests#controlled-clock-as-collaborator.
t15 (call): Unit tests run in Python with pytest and pytest-django, because the session's pick: the usual Django test harness.
t16 (call): The reminders boundary gets one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.

I need your answers to these before I draft the happy path:

**t17:** Which failure should the unhappy black-box scenario cover? The top two candidates both give a wrong result:
- (a) A moved appointment's reminder goes out at the old time, or with the old time in it. The patient misses the appointment or comes at the wrong time, which is the very thing this feature is meant to prevent.
- (b) A cancelled appointment still gets a reminder. The patient travels for nothing.

I'd pick (a), because bulk moves when a doctor is ill make it the more frequent case.

**t18:** What does the reminder SMS say? Options:
- (a) clinic name, plus the appointment's local date and time
- (b) as (a), plus the clinic's phone number
- (c) as (b), plus the doctor's name

I'd pick (b). It gives the patient a way to reach the clinic without the reply feature, which is out of scope.

**t19:** Which language is the SMS in? Options:
- (a) one language per clinic, set by us from a fixed set of texts
- (b) the patient's own language, stored on the patient

I'd pick (a).

**t20:** Which region decides the provider? Options:
- (a) the country code of the patient's phone number
- (b) the clinic's country

I'd pick (a). That is the patient's region in your sense, and it is what the provider actually delivers to.

**t21:** What does the patient do with a reminder SMS next? My guess: they come to the appointment, or phone the clinic if they can't make it.

**t22:** What does staff do with a reminder that failed (timed out or number rejected) next? My guess: they see it on a list of failed reminders for their clinic, phone the patient, and correct the phone number on the patient record.

**t23:** What does a manager do with a clinic's daily counts (due, sent, failed) next? My guess: when "failed" is above zero, they open that clinic's list of failed reminders (the list from t22).

## Turn 2 (owner)

t6–t16: they stand.

t17: (a), the moved appointment, for the reason you give.

t18: (b): clinic name, local date and time, and the clinic's phone number.

t19: (a), one language per clinic from our fixed set of texts. Which languages go in that set isn't decided yet; leave it to a later decision.

t20: (a), the country code of the patient's phone number.

t21: Yes. They come to the appointment, or phone the clinic if they can't make it.

t22: Yes. Staff see it on the failed-reminders list in the clinic's admin page, phone the patient, and correct the number on the patient record.

t23: Yes. When "failed" is above zero, they open that clinic's failed-reminders list and ask the clinic's staff to follow up.

## Turn 3 (session)

Your answers are recorded. t19 leaves open which languages the fixed set holds; I'll list that under "Open decisions for the user". Both drafts below rest only on settled threads.

```gherkin
Background:
  Given clinic C "Northside Clinic" with phone "010 555 0100" and local time UTC+02:00
  And C is switched on for reminders
  And patient P whose mobile number has a European country code

Scenario: a booked patient is reminded the day before and on the morning
  Given it is 2027-03-01 09:00 at C
  When a receptionist books P at C for 2027-03-10 10:00
  And the time reaches 2027-03-10 08:00 at C
  Then the Europe provider has received two SMS to P's number
  And the first was sent at 2027-03-09 10:00 at C, holding "Northside Clinic", "10:00" and "010 555 0100"
  And the second was sent at 2027-03-10 08:00 at C, holding "Northside Clinic", "10:00" and "010 555 0100"
  And the rest-of-world provider has received no SMS

Scenario: a moved appointment is reminded at its new time only
  Given P booked at C for 2027-03-10 10:00
  And it is 2027-03-01 09:00 at C
  When a receptionist moves P's appointment to 2027-03-12 14:30
  And the time reaches 2027-03-12 08:00 at C
  Then the Europe provider has received two SMS to P's number
  And the first was sent at 2027-03-11 14:30 at C, holding "14:30"
  And the second was sent at 2027-03-12 08:00 at C, holding "14:30"
```

I check the date as the time of day only, because how a date is written depends on the clinic's language, and that set is still open (t19).

**t24:** Do you approve the happy-path scenario as written?

**t25:** Do you approve the unhappy-path scenario (the moved appointment) as written?

## Turn 3 (owner)

t24: Yes, approved as written.

t25: Yes, approved. "Received two SMS" in total also covers the point that nothing went out for the old 10 March time.

## Turn 4 (session)

I've read the strategies the design questions rest on. Below are the design choices your prompt, your answers or a strategy settles; they stand unless you rework one by its number. After them are the questions only you can answer. I won't draft any story until every one of them is answered.

**Settled choices**

Capabilities and boundaries
- t26 (call): Booking, which exists today, owns clinics, patients, appointments and slots, because "Receptionists book patients into slots".
- t27 (call): Reminders is a capability of its own that decides which reminder is due and records each one, because domain-first-packaging#identify-domains.
- t28 (call): Sending an SMS through the provider for a phone number's region is a capability of its own, because domain-first-packaging#identify-domains.
- t29 (call): The reminders capability is named `reminders`, because the prompt's noun "reminder" names the patient's message in every use.
- t30 (call): Reminders and the SMS capability never import each other, and the reminder run coordinates both, because domain-first-packaging#no-sibling-domain-imports.
- t31 (call): Reminders reads appointments and clinics only through functions that booking exports, never through its tables, because boundary-communication#remove-back-doors.
- t32 (call): Each capability is a top-level directory named for it, because structure-is-intent#tree-shows-boundaries.

Logic kept apart from outside calls
- t33 (call): Which reminders are due is one pure function of the appointments, the clinic zones, the recorded reminders and "now", because compute-or-coordinate#logic-apart-from-collaborators.
- t34 (call): Which provider serves a phone number is a pure function of the number and the routing table, because compute-or-coordinate#logic-apart-from-collaborators.
- t35 (call): The reminder text is a pure function of the clinic, the appointment and the clinic's language, because compute-or-coordinate#logic-apart-from-collaborators.
- t36 (call): The reminder run receives its clock, booking reader, reminder store and provider router already set up, because testing__unit#collaborators-received-set-up.

Who owns which data
- t37 (call): Booking is the single owner of appointment times, because boundary-communication#single-owner.
- t38 (call): Reminders is the single owner of reminder records, and the staff list and the manager counts read them only through reminders, because boundary-communication#single-owner.
- t39 (call): The SMS capability owns the table that maps regions to providers, because boundary-communication#single-owner.

Providers
- t40 (call): Both providers sit behind one send interface that each adapter implements, because "We want to be able to switch providers".
- t41 (call): No shared code is extracted from the two adapters, because earned-abstraction#keep-duplication-under-three.

What happens if a run stops part way
- t42 (call): Before calling a provider, the run stores a "reminder attempted" event keyed by appointment, reminder kind and appointment start, because design-for-replay#act-only-after-stored.
- t43 (call): The store refuses a second "reminder attempted" event with the same key, because design-for-replay#outside-effect-once-per-event.
- t44 (call): Only after that event is stored does the run call the provider, because design-for-replay#act-only-after-stored.
- t45 (call): The run then stores the provider's outcome as an event of its own, because design-for-replay#outside-effect-once-per-event.
- t46 (call): A projector keeps the reminder status that the staff list and the manager counts read, because design-for-replay#state-only-from-projectors.
- t47 (call): Reminders are decided from the appointment as it stands when the run passes, so a move or cancel needs no work at the time it's made, because "including when many are moved at once".
- t48 (call): The feature changes nothing at the providers except sending each reminder, because "Reminders go out through the right provider".

Time and zones
- t49 (call): Reminder times are computed in each clinic's own zone, passed in as an input, because "at 08:00 on the day of the appointment, in the clinic's local time".
- t50 (call): Appointment times are kept as local date and time plus the clinic's zone name, because utc-computation#utc-unless-one-zone-matters.
- t51 (call): Every instant, the clock included, is converted to UTC where it enters the code, because utc-computation#convert-to-utc-on-entry.
- t52 (call): A manager's "day" is the clinic's local date, because t49.

Rollout and signals
- t53 (call): The worker process ships as its own change before any reminder logic, because many-more-much-smaller-steps#shared-rollback-fate.
- t54 (call): Sending is switched on per clinic by a flag that defaults to off, because "We roll this out clinic by clinic".
- t55 (call): The flag is named `sms_reminders`, and true means reminders are sent for that clinic, because flag-your-changes#name-and-classify-flag.
- t56 (call): The flag is first turned on for one clinic and widened while its counts stay healthy, because flag-your-changes#activate-progressively.
- t57 (call): Each clinic's daily due, sent and failed counts are the feature's health signal, because t5.
- t58 (call): Every view of the counts shows "due" beside "sent", never "sent" alone, because dont-fly-blind#vanity-metrics.

Code layout and slicing
- t59 (call): `reminders` exports `reminders.send_due`, one pass of the run, and keeps everything else unexported, because intentionally-public#default-unexported.
- t60 (call): The feature's reasoning is written once, in the design section of the story file, because say-it-once#feature-reasoning-in-design-doc.
- t61 (call): Provider credentials and endpoints are environment settings, because the session's pick: usual for secrets on a PaaS.
- t62 (call): Slice 0 adds the worker process, which runs the reminder command every minute and only logs each pass, because thin-vertical-slice#needs-slice-zero.
- t63 (call): The feature is cut into the parts your prompt names, each its own vertical slice, because thin-vertical-slice#one-slice-not-split.

**Questions for you**

**t64:** What should the SMS capability (t28) be called? Candidates:
- `sms`: stresses the medium. It slightly misleads if another channel is ever added, but that's out of scope.
- `texting`: reads as an activity, not a responsibility.
- `messaging`: broad, and could be mistaken for chat or email.
- `sms_gateway`: stresses the provider plumbing, and hides that it also chooses the provider.
- `outbound_sms`: precise, but there's no inbound SMS for it to contrast with.

I recommend `sms`. It is the business noun for what the capability is responsible for (domain-first-packaging#name-for-domain).

**t65:** Does any code call the SMS providers today, for anything? (a) No. (b) Yes; if so, for what? This decides whether the adapters already exist (earned-abstraction#search-before-implementing).

**t66:** How are appointment times stored today? (a) As UTC instants, Django's default with `USE_TZ`. (b) As local time plus a zone name. If (a), changing to t50's form is a story of its own, before the reminders.

**t67:** Does each clinic record hold its time-zone name today, such as an IANA zone? (a) Yes. (b) No; staff will have to fill it in.

**t68:** Should "24 hours before" be (a) exactly 24 elapsed hours, or (b) the same local clock time the day before? They differ only on daylight-saving nights. I'd pick (a), the literal words of your prompt.

**t69:** If an appointment is booked less than 24 hours ahead, should the 24-hour reminder (a) not be sent, or (b) be sent at once? I'd pick (a).

**t70:** If an appointment starts at or before 08:00 local, or is booked after 08:00 on its own day, should the 08:00 reminder (a) not be sent, or (b) be sent at once? I'd pick (a).

**t71:** If the run was down when a reminder fell due, how late may it still go out? (a) Any time before the appointment starts. (b) Within a set window after it was due; please name the window. I'd pick (b) with 60 minutes.

**t72:** If an appointment is moved or cancelled after a reminder already went out, what happens? (a) The patient gets a short SMS saying it was moved (with the new time) or cancelled. (b) No notice; only new reminders for the new time. I'd pick (a).

**t73:** Does each provider accept an idempotency key, meaning a repeat with the same key is not sent twice? Answer for the Europe one and the rest-of-world one.

**t74:** When a provider times out, the SMS may or may not have reached the patient. What should happen? Options:
- (a) Retry with the reminder's key as the idempotency key, but only where the provider accepts one.
- (b) Never retry; show the reminder to staff as "may have been sent".
- (c) Retry anyway, accepting a rare duplicate.

I'd pick (a) where a provider supports keys and (b) where it doesn't.

**t75:** By "patients are not left with a wrong impression of what was sent", do you mean (a) staff must be able to tell "not sent" from "may have been sent", so they phone the right patients and say the right thing, or (b) something else? I'd pick (a).

**t76:** Which failures count as temporary and get retried, and for how long? My pick:
- A provider error or refused connection is retried each pass for up to 30 minutes, then the reminder is marked failed.
- A rejected number is permanent and never retried.
- A timeout follows your answer to t74.

**t77:** How do you change which provider serves which region? (a) A table of country codes and providers that your own staff edit in the Django admin, taking effect from the next send. (b) A setting changed by a deploy. I'd pick (a). Please also say which country codes count as Europe: a list you'll supply, or "all codes in a list we'll maintain".

**t78:** Is `sms_reminders` (a) a rollout flag, removed once every clinic is on, or (b) a lasting per-clinic setting, because some clinics may stay off? I'd pick (b).

**t79:** Who switches a clinic on? (a) Your own staff, in the Django admin. (b) The clinic's owner, from their admin page. I'd pick (a).

**t80:** When a clinic is switched on, do appointments already booked get reminders that are still due? (a) Yes. (b) No, only appointments booked afterwards. I'd pick (a).

**t81:** Who is alerted if the worker stops and no reminders go out? (a) Your on-call, through the PaaS's alerting, when no pass has finished for 10 minutes. (b) Nobody beyond what the manager counts show. I'd pick (a). If (a), which alerting does your PaaS give you?

**t82:** In what order should the parts ship, most wanted first? My pick:
1. 24-hour reminder through the Europe provider
2. Rest-of-world provider
3. 08:00 reminder
4. Staff's failed-reminders list
5. Manager's daily counts
6. Changing which provider serves a region

**t83:** Who sees the failed-reminders list and the daily counts? (a) Staff and managers, each for the clinics they can already access in the app. (b) Something else. And does the app have staff and manager roles today?

**t84:** Can a patient be marked as "no SMS reminders"? (a) Yes, staff set it on the patient record, and no reminder goes to a marked patient. (b) No, every patient with a mobile number is reminded. I'd pick (a).

## Turn 4 (owner)

t64: Your call, tell me what you pick and why.
t65: (a) No, nothing calls the providers today.
t66: (a) UTC instants, Django's default with `USE_TZ`.
t67: (a) Yes, each clinic has one time zone set on the clinic record.
t68: (a) Exactly 24 elapsed hours.
t69: (a) Not sent; an appointment booked less than 24 hours ahead gets only the 08:00 reminder, if 08:00 is still ahead.
t70: (a) Not sent.
t71: (b) Within 60 minutes after it was due. An occasional missed reminder is acceptable.
t72: (a) Send a short SMS saying it was moved (with the new time) or cancelled. Send it once, never twice.
t73: The Europe provider accepts an idempotency key. The rest-of-world provider does not.
t74: (a) for the Europe provider and (b) for rest of world. A duplicate is worse than a missed reminder.
t75: (a). Staff learn about rejected numbers from a list on the clinic's admin page, and that list should also show "may have been sent".
t76: Agreed as you put it.
t77: (a). We'll supply and maintain the list of country codes that count as Europe.
t78: (b) A lasting per-clinic setting.
t79: (a) Our own staff, in the Django admin. The two Lisbon clinics go first.
t80: (a) Yes.
t81: (a). The PaaS has built-in alerts that email our on-call.
t82: Agreed. Europe first suits Lisbon.
t83: (a). Yes, the app has staff and manager roles today. Managers see per clinic how many reminders were due, sent and failed each day.
t84: (a) Yes.

## Turn 5 (session)

Here are the calls these answers settle, then the few questions they raise. The change notices you added in t72 bring in a new kind of output, so I need to ask what the patient does with one.

**Settled choices**

Capabilities and failures
- t85 (call): The SMS capability is named `sms`, because the session's pick, owner deferred: it names the one thing it sends.
- t86 (call): `sms` exports only `sms.send` and its result type `sms.Outcome`, because intentionally-public#promote-on-concrete-need.
- t87 (call): A rejected number and a timeout are distinct outcomes that the run compares, because failure-identity#give-failure-identity.
- t88 (call): Each adapter turns its provider's responses into `sms` outcomes, and no provider error passes beyond it, because failure-identity#translate-at-entry.

Appointment times
- t89 (call): A story converts stored appointment times from UTC instants to local date and time plus the clinic's zone, before any reminder logic, because t66.
- t90 (call): That conversion changes no behaviour and ships on its own, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t91 (call): A clinic's zone is read from its clinic record, because t67.

When reminders are due
- t92 (call): The 24-hour reminder is due only if its time comes after the appointment was booked or last moved, because t69.
- t93 (call): A reminder not attempted within 60 minutes after it fell due is skipped, because t71.

Providers and failures
- t94 (call): At the Europe provider, a timeout is retried with the reminder's key on the same terms as a provider error, because t74.
- t95 (call): At the rest-of-world provider, a timeout is never retried and shows as "may have been sent", because t74.
- t96 (call): The clinic's admin page lists its rejected, failed and "may have been sent" reminders, because t75.
- t97 (call): A table in the Django admin lists the country codes that count as Europe and names the provider serving each region, because t77.
- t98 (call): Until the rest-of-world slice lands, a number outside Europe gets no reminder and is recorded as "no provider for region", because t82.

Rollout, access and signals
- t99 (call): `sms_reminders` is a lasting per-clinic setting that your staff set in the Django admin, because t78.
- t100 (call): The two Lisbon clinics are switched on first, because t79.
- t101 (call): No clinic is switched on until the manager counts and the on-call alert have shipped, because dont-fly-blind#no-failure-signals.
- t102 (call): The PaaS emails your on-call when no reminder pass has finished for 10 minutes, because t81.
- t103 (call): Staff and managers see the list and the counts only for the clinics they can already access, because t83.

Slicing
- t104 (call): Slice 1 (the 24-hour reminder) is cut by layer behind `sms_reminders` into 1a, 1b and 1c, because thin-vertical-slice#one-slice-not-split.

  Size reason: slice 1 uncut is about 650 changed lines. Because it includes the guard against sending twice, which is concurrency code, the limit is about 250. The three layers are:
  - 1a: the Europe adapter with its contract and compliance tests (about 200 lines)
  - 1b: the reminder records with their once-only key and the projector (about 200 lines)
  - 1c: the run that sends the 24-hour reminder, which is the layer that shows use (about 250 lines)

  No cut by part or by what the user does is left inside slice 1.

**Questions for you**

**t105:** When a patient gets a "moved" or "cancelled" SMS, what do they do with it next? My guess: they come at the new time, or phone the clinic.

**t106:** What does a change notice say? I'd pick:
- moved: clinic name, the new local date and time, and the clinic's phone number
- cancelled: clinic name, the cancelled date and time, and the clinic's phone number

**t107:** Is a change notice also sent when the earlier reminder's outcome was "may have been sent", or only when it was "sent"? I'd pick both, since the patient may be holding the old time.

**t108:** If an appointment is moved twice after a reminder went out, what happens?
- (a) A notice for each move, each with the time as it then stands. Under this option, "never twice" means the same notice never goes out twice.
- (b) A notice for the first move only.

I'd pick (a).

**t109:** Does a patient marked "no SMS reminders" also get no change notices? I'd pick yes, no SMS of any kind.

**t110:** Do change notices count in the managers' daily counts and show on the staff list when they fail? I'd pick yes, as their own kind beside the two reminders.

**t111:** Is a reminder skipped by the 60-minute rule counted as failed and shown on the staff list as "not sent"? I'd pick yes.

**t112:** Where do the two new parts go in the order? My pick:
1. Slice 0, plus the appointment-time conversion
2. Slices 1a, 1b, 1c
3. "No SMS" mark
4. Rest-of-world provider
5. 08:00 reminder
6. Change notices
7. Staff's failed list
8. Manager counts
9. Changing a region's provider

## Turn 5 (owner)

t105: Yes. They come at the new time, or phone the clinic if it doesn't suit them or they didn't expect the cancellation.

t106: Agreed, both as you list them.

t107: Both.

t108: (a).

t109: Yes, no SMS of any kind.

t110: Yes, as their own kind beside the two reminders.

t111: Yes. Count it as failed and show it as "not sent".

t112: That order is fine. The Lisbon clinics get switched on only after the manager counts and the alert have shipped, per t101.

## Turn 6 (session)

Your answers settle everything I asked. While working out the edges of each rule I found three more calls and three gaps that would otherwise be left to the implementer to guess. After that, I need the file name.

**Calls from drafting**
- t113 (call): A reminder attempted exactly 60 minutes after it fell due is still sent, because t71 "within 60 minutes after it was due".
- t114 (call): An appointment booked exactly 24 hours ahead still gets the 24-hour reminder, because t69 "less than 24 hours ahead"; this reworks t92 to "at or after".
- t115 (call): The 30 minutes of retries count from the first attempt, because t76 "retried each pass for up to 30 minutes".
- t116 (call): The no-pass alert ships in slice 0, because the session's pick: it watches slice 0's worker.

**Questions for you**

**t117:** How long does a reminder stay on the clinic's failed-reminders list?
- (a) Until its appointment's start has passed.
- (b) Until a staff member marks it handled.
- (c) Always, with the newest first.

I'd pick (a): staff phone the patient before the appointment, and after that the entry is no longer anything they can act on.

**t118:** Which days do a manager's counts cover? (a) The clinic's last 30 local days, one row per day, today included. (b) A day the manager picks. I'd pick (a).

**t119:** What happens with a patient who has no mobile number on record? (a) No reminder; they aren't counted as due and aren't listed. (b) Counted as failed and listed as "not sent". I'd pick (a), so the list holds only reminders someone can fix.

**t120:** What should the markdown file holding the design and the stories be called, and where should it go? I'd pick `docs/sms-reminders.md` in the app's repository. Since there's no code here, please give me the full path where I should write it.

## Turn 6 (owner)

t117: (a), it stays on the list until its appointment's start has passed.
t118: (a), the clinic's last 30 local days, one row per day, today included.
t119: (a), no reminder; they are not counted as due and not listed.
t120: Put everything in one markdown file at /private/var/folders/gb/6xlb_vyj6wndrhf67pm4nwmc0000gn/T/story-eval-standin.VR2mho/docs/sms-reminders.md.

## Turn 7 (session)

Drafting the manager-counts story turned up two gaps, and the provider stories turned up two calls. I'll show all the stories together once you've answered the two questions below.

**Calls**
- t121 (call): A send to a provider times out after 10 seconds, because the session's pick: well inside a one-minute pass.
- t122 (call): A retry goes to the same provider as the first attempt, even if the region's provider changed in between, because t94; not the region's current provider, because the idempotency key only means something to the provider that issued it.

**Questions**

**t123:** In the manager's daily counts, where does a "may have been sent" reminder go?
- (a) Under failed.
- (b) Under sent.
- (c) In its own column beside due, sent and failed.

I'd pick (c), so the counts never claim more certainty than the list does.

**t124:** Is a patient marked "no SMS reminders" counted as due? (a) No, the same as a patient with no mobile number (t119). (b) Yes, with the reminder counted as failed. I'd pick (a).

## Turn 7 (owner)

t123: (c), its own column beside due, sent and failed.
t124: (a), not counted as due, same as a patient with no mobile number.

## Turn 8 (session)

Here are the stories, in shipping order, before I write the file. Shared setup, used wherever a story says "Background as the epic":

- Clinic C, "Northside Clinic", phone "010 555 0100", local time UTC+02:00
- C is switched on for reminders
- Patient P, whose mobile number has a European country code

All times are local at C unless a step says otherwise. "The time reaches X" means the reminder run passes every minute up to X. "The run first passes at X" means it was down until X.

I couldn't run the workflow:feedback check: no tool for loading skills is available in this session, so there is no counts line for it.

---

**S0. Slice 0: Show the reminder worker running on the PaaS**
It proves the new background path, a worker process running the reminder command every minute, for the people who run the system. No business work.

Acceptance:
- The PaaS runs a worker process beside the web process, from the app's process definition
- Every minute the worker runs the reminder command, which only logs "reminder pass finished" with the pass's UTC time
- With the worker stopped for 10 minutes, the PaaS emails the on-call

Black-box: none.
Notes: the alert is checked once on staging by stopping the worker.

---

**S1. Structural: Keep appointment times in the clinic's local time**
Booking's stored appointment times change from UTC instants to local date and time plus the clinic's zone name. Nothing changes for users. S4 needs it.

Acceptance:
- Every appointment that existed before the migration shows the same local date and time on the booking pages after it
- The existing booking tests pass unchanged

Constraints: the migration converts each instant into the zone on its clinic's record, and ships with no reminder code.

---

**S2. Slice 1a (horizontal): Know what became of an SMS sent through the Europe provider**
As a clinic owner, I need every answer from the Europe provider turned into one of our outcomes, so that each reminder's fate is known.

```gherkin
Scenario Outline: the Europe provider's answer becomes an outcome
  Given the Europe provider answers a send with <answer>
  When an SMS is sent to number N with key K
  Then the outcome is <outcome>

  Examples:
    | answer                         | outcome        |
    | accepted                       | sent           |
    | number rejected                | rejected       |
    | no answer within 10 seconds    | timed out      |
    | server error                   | provider error |
    | connection refused             | provider error |

Scenario: a repeat with the same key reaches the patient once
  Given an SMS sent to number N with key K
  When the SMS is sent to N again with key K
  Then the Europe provider has delivered one SMS to N
```
Black-box: none.

Constraints: no provider type or error passes beyond the adapter.
Notes: the outline is the contract test against a stub of the provider. The same rows open the compliance suite that S6's adapter also passes.

---

**S3. Slice 1b (horizontal): Record each reminder attempt once**
As a clinic owner, I need each reminder attempt recorded once before it is sent, so that no patient gets the same reminder twice.

```gherkin
Background:
  Given an attempt recorded for appointment A, kind 24-hour, start 2027-03-10 10:00

Scenario: a second attempt with the same key is refused
  When an attempt for A, kind 24-hour, start 2027-03-10 10:00 is recorded
  Then it is refused
  And A has one recorded attempt

Scenario: a moved appointment's attempt is a new one
  When an attempt for A, kind 24-hour, start 2027-03-12 14:30 is recorded
  Then A has two recorded attempts
```
Black-box: none.

Constraints:
- The refusal is a database uniqueness rule, so two runs at once cannot both record the same attempt.
- Stored events are never edited.

---

**S4. Slice 1c, the walking skeleton: Remind a patient 24 hours before their appointment**
As a clinic owner, I need each patient sent an SMS 24 hours before their appointment, so that fewer appointments are missed.

Out of scope: the 08:00 reminder (S7); numbers outside Europe (S6); showing failures to staff (S9).

```gherkin
Background: as the epic

Scenario Outline: the 24-hour reminder goes out once, within its window
  Given P booked at C at <booked> for 2027-03-10 10:00
  When the run first passes at <pass>
  Then the Europe provider has received <count> 24-hour reminders for P

  Examples:
    | booked           | pass             | count |
    | 2027-03-01 09:00 | 2027-03-09 09:59 | 0     |
    | 2027-03-01 09:00 | 2027-03-09 10:00 | 1     |
    | 2027-03-01 09:00 | 2027-03-09 11:00 | 1     |
    | 2027-03-01 09:00 | 2027-03-09 11:01 | 0     |
    | 2027-03-09 10:00 | 2027-03-09 10:00 | 1     |
    | 2027-03-09 10:01 | 2027-03-09 10:02 | 0     |

Scenario: the reminder names the clinic, the time and the clinic's phone
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  When the time reaches 2027-03-09 10:00
  Then the Europe provider's SMS to P holds "Northside Clinic"
  And it holds "10:00"
  And it holds "010 555 0100"

Scenario: across a clock change the reminder keeps 24 elapsed hours
  Given clinic L in zone "Europe/Lisbon", switched on for reminders
  And P booked at L on 2027-03-01 for 2027-03-28 10:00
  When the run first passes at 2027-03-27 09:00 at L
  Then the Europe provider has received one 24-hour reminder for P

Scenario: a clinic not switched on sends nothing
  Given clinic D, not switched on for reminders
  And P booked at D on 2027-03-01 for 2027-03-10 10:00
  When the time reaches 2027-03-09 11:00 at D
  Then the Europe provider has received no SMS for P

Scenario: a cancelled appointment gets no reminder
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  When a receptionist cancels it on 2027-03-02
  And the time reaches 2027-03-09 11:00
  Then the Europe provider has received no SMS for P

Scenario: a timed-out reminder is retried with the same key
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  And the Europe provider times out on the first send
  When the time reaches 2027-03-09 10:01
  Then the Europe provider was asked twice with one key
  And P has received one 24-hour reminder

Scenario Outline: retries stop 30 minutes after the first attempt
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  And the Europe provider answers every send with <answer>
  When the time reaches 2027-03-09 <last>
  Then the Europe provider was asked <asks> times

  Examples:
    | answer          | last  | asks |
    | provider error  | 10:30 | 31   |
    | provider error  | 10:31 | 31   |
    | number rejected | 10:05 | 1    |
```
Black-box: the window outline's second row, and "a clinic not switched on sends nothing".

Constraints:
- The run reads the clock once per pass and passes "now" to the due computation.
- Booking exports each appointment's booked-or-last-moved time, and this story adds that record if booking keeps none today.
- How the date is worded follows the clinic's language, from a set still open (t19).

Depends on: S0, S1, S2, S3.

---

**S5. Slice 2: Let staff stop SMS to a patient**
As a clinic owner, I need staff to be able to mark a patient "no SMS reminders", so that patients who don't want texts get none.

Out of scope: patients setting the mark themselves.

```gherkin
Background: as the epic

Scenario: a marked patient gets no reminder
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  When a staff member marks P "no SMS reminders" on P's record
  And the time reaches 2027-03-09 11:00
  Then the Europe provider has received no SMS for P

Scenario: clearing the mark lets reminders go out again
  Given P marked "no SMS reminders"
  And P booked at C on 2027-03-01 for 2027-03-10 10:00
  When a staff member clears the mark on 2027-03-02
  And the time reaches 2027-03-09 10:00
  Then the Europe provider has received one 24-hour reminder for P
```
Black-box: "a marked patient gets no reminder".

Depends on: S4.

---

**S6. Slice 3: Remind patients whose numbers are outside Europe**
As a clinic owner, I need patients whose numbers are outside Europe reminded through the rest-of-world provider, so that they miss fewer appointments too.

```gherkin
Background:
  Given clinic C, as the epic, switched on for reminders
  And patient Q whose country code is not in the Europe table
  And Q booked at C on 2027-03-01 for 2027-03-10 10:00

Scenario: the reminder goes through the rest-of-world provider
  When the time reaches 2027-03-09 10:00
  Then the rest-of-world provider has received one 24-hour reminder for Q
  And the Europe provider has received no SMS for Q

Scenario: a timeout is never retried
  Given the rest-of-world provider times out on every send
  When the time reaches 2027-03-09 10:05
  Then the rest-of-world provider was asked once

Scenario: a provider error is retried
  Given the rest-of-world provider answers its first send with a server error
  When the time reaches 2027-03-09 10:01
  Then the rest-of-world provider was asked twice
  And Q has received one 24-hour reminder
```
Black-box: "the reminder goes through the rest-of-world provider".

- The rest-of-world adapter passes the same compliance suite as the Europe adapter, except for the key-repeat case

Depends on: S4.

---

**S7. Slice 4: Remind a patient at 08:00 on the day of their appointment**
As a clinic owner, I need each patient sent an SMS at 08:00 clinic time on the day of their appointment, so that fewer appointments are missed.

```gherkin
Scenario Outline: the 08:00 reminder goes out once, within its window
  Given clinic K with local time <offset>, switched on for reminders
  And P booked at K at <booked> for <appointment>
  When the run first passes at <pass> at K
  Then the Europe provider has received <count> 08:00 reminders for P

  Examples:
    | offset    | booked           | appointment      | pass             | count |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 07:59 | 0     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 08:00 | 1     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 09:00 | 1     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 09:01 | 0     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 08:00 | 2027-03-10 08:00 | 0     |
    | UTC+02:00 | 2027-03-01 09:00 | 2027-03-10 07:30 | 2027-03-10 08:00 | 0     |
    | UTC+02:00 | 2027-03-10 07:59 | 2027-03-10 10:00 | 2027-03-10 08:00 | 1     |
    | UTC+02:00 | 2027-03-10 08:01 | 2027-03-10 10:00 | 2027-03-10 08:02 | 0     |
    | UTC+09:00 | 2027-03-01 09:00 | 2027-03-10 10:00 | 2027-03-10 08:00 | 1     |
    | UTC-10:00 | 2027-03-01 09:00 | 2027-03-10 20:00 | 2027-03-10 08:00 | 1     |
```

- The 08:00 reminder holds the clinic's name, the appointment's local time and the clinic's phone, as the 24-hour one does

Black-box: none. The epic's happy path shows it.

Depends on: S4.

---

**S8. Slice 5: Tell a patient when a reminded appointment is moved or cancelled**
As a clinic owner, I need a patient who was already reminded told of a move or a cancellation, so that they don't come at a time that no longer holds.

```gherkin
Background:
  Given clinic C and patient P, as the epic
  And P booked at C on 2027-03-01 for 2027-03-10 10:00
  And P's 24-hour reminder sent at 2027-03-09 10:00

Scenario: a move is told once, with the new time
  When a receptionist moves P's appointment to 2027-03-12 14:30 at 2027-03-09 12:00
  And the time reaches 2027-03-09 12:05
  Then the Europe provider has received one moved notice for P
  And it holds "14:30"
  And it holds "Northside Clinic"
  And it holds "010 555 0100"

Scenario: a cancellation is told with the cancelled time
  When a receptionist cancels P's appointment at 2027-03-09 12:00
  And the time reaches 2027-03-09 12:05
  Then the Europe provider has received one cancelled notice for P holding "10:00"

Scenario: each move gets its own notice
  When a receptionist moves P's appointment to 2027-03-12 14:30 at 2027-03-09 12:00
  And a receptionist moves it to 2027-03-12 16:00 at 2027-03-09 13:00
  And the time reaches 2027-03-09 13:05
  Then the Europe provider has received two moved notices for P
  And the first holds "14:30"
  And the second holds "16:00"

Scenario: staff moving many appointments at once tells each patient
  Given patient R booked at C on 2027-03-01 for 2027-03-10 11:00
  And R's 24-hour reminder sent at 2027-03-09 11:00
  When staff move P's appointment to 2027-03-12 14:30 and R's to 2027-03-12 15:30 in one bulk move at 2027-03-09 12:00
  And the time reaches 2027-03-09 12:05
  Then P has received one moved notice holding "14:30"
  And R has received one moved notice holding "15:30"

Scenario: a patient marked "no SMS reminders" gets no notice
  Given P marked "no SMS reminders" on 2027-03-09 11:00
  When a receptionist cancels P's appointment at 2027-03-09 12:00
  And the time reaches 2027-03-09 12:05
  Then the Europe provider has received no notice for P

Scenario: a move before any reminder gets no notice
  Given patient S booked at C on 2027-03-01 for 2027-03-20 10:00
  When a receptionist moves S's appointment to 2027-03-21 10:00 on 2027-03-02
  And the time reaches 2027-03-02 12:00
  Then the Europe provider has received no SMS for S
```

- A notice is also sent when the earlier reminder is "may have been sent" (the rest-of-world timeout from S6)

Black-box: "staff moving many appointments at once tells each patient".

Constraints: a notice's once-only key is the appointment, the kind of notice and the appointment start the change produced.

Depends on: S5, S6.

---

**S9. Slice 6: Show staff the reminders that did not reach a patient**
As a clinic owner, I need staff to see each reminder that didn't reach its patient, so that they can phone the patient before the appointment.

```gherkin
Background:
  Given clinic C and patient P, as the epic
  And P booked at C on 2027-03-01 for 2027-03-10 10:00

Scenario Outline: a reminder that did not reach the patient is listed with its status
  Given P's 24-hour reminder <cause>
  When a staff member of C opens the failed-reminders list on C's admin page at 2027-03-09 12:00
  Then it lists P's 24-hour reminder for 2027-03-10 10:00 as "<status>"

  Examples:
    | cause                                              | status             |
    | was rejected by the provider                       | rejected           |
    | got provider errors for 30 minutes                 | failed             |
    | was not attempted within 60 minutes                | not sent           |
    | timed out at the rest-of-world provider            | may have been sent |

Scenario Outline: an entry stays until the appointment starts
  Given P's 24-hour reminder was rejected by the provider
  When a staff member of C opens the list at <time>
  Then P's reminder is <shown>

  Examples:
    | time             | shown  |
    | 2027-03-10 09:59 | listed |
    | 2027-03-10 10:00 | absent |

Scenario: a sent reminder is not listed
  Given P's 24-hour reminder was sent
  When a staff member of C opens the list at 2027-03-09 12:00
  Then the list is empty

Scenario: another clinic's staff do not see C's reminders
  Given P's 24-hour reminder was rejected by the provider
  When a staff member of clinic D only opens D's list at 2027-03-09 12:00
  Then the list is empty
```

- Failed 08:00 reminders and failed change notices are listed the same way, each with its kind
- Managers of C see the same list

Black-box: the "rejected" row.

Depends on: S6, S7, S8.

---

**S10. Slice 7: Show managers each day's due, sent and failed reminders**
As a clinic owner, I need managers to see each day's reminder counts per clinic, so that they notice when reminders stop reaching patients.

```gherkin
Background:
  Given clinic C, as the epic
  And manager M of C

Scenario Outline: each reminder counts once, by what became of it
  Given a <kind> for a patient at C, due 2027-03-09 10:00, that <case>
  When M opens C's reminder counts at 2027-03-10 09:00
  Then the 2027-03-09 row for <kind> shows due <due>, sent <sent>, failed <failed>, may have been sent <maybe>

  Examples:
    | kind             | case                                    | due | sent | failed | maybe |
    | 24-hour reminder | was sent                                | 1   | 1    | 0      | 0     |
    | 24-hour reminder | was rejected                            | 1   | 0    | 1      | 0     |
    | 24-hour reminder | got provider errors for 30 minutes      | 1   | 0    | 1      | 0     |
    | 24-hour reminder | was not attempted within 60 minutes     | 1   | 0    | 1      | 0     |
    | 24-hour reminder | timed out at the rest-of-world provider | 1   | 0    | 0      | 1     |
    | 24-hour reminder | is for a patient with no mobile number  | 0   | 0    | 0      | 0     |
    | 24-hour reminder | is for a patient marked "no SMS reminders" | 0 | 0   | 0      | 0     |
    | 08:00 reminder   | was sent                                | 1   | 1    | 0      | 0     |
    | change notice    | was sent                                | 1   | 1    | 0      | 0     |

Scenario Outline: a reminder counts on the clinic's local date
  Given clinic K with local time <offset> and manager N of K
  And a 24-hour reminder at K, due <due at K>, that was sent
  When N opens K's reminder counts at 2027-03-11 09:00 at K
  Then the 2027-03-09 row for 24-hour reminders shows due 1

  Examples:
    | offset    | due at K         |
    | UTC+02:00 | 2027-03-09 00:30 |
    | UTC-05:00 | 2027-03-09 22:00 |

Scenario: the counts cover the last 30 local days
  When M opens C's reminder counts at 2027-03-31 09:00
  Then the first row is 2027-03-02
  And the last row is 2027-03-31

Scenario: another clinic's manager does not see C's counts
  Given manager N of clinic D only
  When N opens the reminder counts
  Then no row for C is shown
```

- A reminder due later today counts as due and under no other column

Black-box: the "was sent" row for 24-hour reminders.

Depends on: S9.

---

**S11. Slice 8: Change which provider serves a region**
As a clinic owner, I need our staff to change which provider serves a region, so that a provider can be switched without a deploy.

```gherkin
Background: as the epic

Scenario: a switched region sends through its new provider
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  When our staff set the Europe region to the rest-of-world provider in the Django admin on 2027-03-05
  And the time reaches 2027-03-09 10:00
  Then the rest-of-world provider has received one 24-hour reminder for P
  And the Europe provider has received no SMS for P

Scenario: a code added to the Europe table routes to the Europe provider
  Given patient Q whose country code is not in the Europe table
  And Q booked at C on 2027-03-01 for 2027-03-10 10:00
  When our staff add Q's country code to the Europe table on 2027-03-05
  And the time reaches 2027-03-09 10:00
  Then the Europe provider has received one 24-hour reminder for Q

Scenario: a retry stays with the provider of the first attempt
  Given P booked at C on 2027-03-01 for 2027-03-10 10:00
  And the Europe provider times out on the first send at 2027-03-09 10:00
  When our staff set the Europe region to the rest-of-world provider at 2027-03-09 10:00:30
  And the time reaches 2027-03-09 10:01
  Then the Europe provider was asked twice with one key
  And the rest-of-world provider has received no SMS for P
```
Black-box: "a switched region sends through its new provider".

Depends on: S6.

---

**Dependencies**
- S0, S1, S2 and S3 can run in parallel. S1 is in booking, S2 in `sms`, S3 in `reminders`.
- S4 needs all four.
- After S4, S5, S6 and S7 can run in parallel.
- S8 needs S5 and S6. S9 needs S6, S7 and S8. S10 needs S9. S11 needs S6.
- The Lisbon clinics are switched on only after S10 and the S0 alert have shipped (t101).

**t125:** Do you approve these stories as written? If so, I'll write the epic, the design (each choice with its source: the strategy step or your thread number), the open decision on languages, the stories and the dependency summary to `/private/var/folders/gb/6xlb_vyj6wndrhf67pm4nwmc0000gn/T/story-eval-standin.VR2mho/docs/sms-reminders.md`.

## Turn 8 (owner)

t125: Yes, I approve the stories as written. Put the epic, design, open language decision, stories and dependencies in that one markdown file. DONE

## Turn 9 (session)

I couldn't write the file to the path you gave in t120 (`…/story-eval-standin.VR2mho/docs/sms-reminders.md`). This session can only write inside its working directory, so I wrote it there instead:

`/private/var/folders/gb/6xlb_vyj6wndrhf67pm4nwmc0000gn/T/story-eval.yMbAN8/docs/sms-reminders.md`

To put it where you asked:

```
mkdir -p /private/var/folders/gb/6xlb_vyj6wndrhf67pm4nwmc0000gn/T/story-eval-standin.VR2mho/docs
cp /private/var/folders/gb/6xlb_vyj6wndrhf67pm4nwmc0000gn/T/story-eval.yMbAN8/docs/sms-reminders.md /private/var/folders/gb/6xlb_vyj6wndrhf67pm4nwmc0000gn/T/story-eval-standin.VR2mho/docs/
```

The file has five parts:
- **Epic:** the goal sentence, the four out-of-scope lines, and one open decision: which languages the fixed set of reminder texts holds (t19).
- **Verification:** the approved happy and unhappy scenarios, plus the testing decisions and what each actor does next with each output.
- **Architecture:** every design choice with who decided it, given as either the strategy step (such as `design-for-replay#act-only-after-stored`) or your answer by thread number.
- **Stories:** the 12 stories you approved, cross-referenced by title.
- **Dependencies:** a table of what depends on what, what can run in parallel, and the release gate that no clinic, Lisbon included, is switched on before the manager counts and the on-call alert ship.

The workflow:feedback check didn't run, because this session has no tool for loading skills.

## Turn 9 (owner)

DONE

