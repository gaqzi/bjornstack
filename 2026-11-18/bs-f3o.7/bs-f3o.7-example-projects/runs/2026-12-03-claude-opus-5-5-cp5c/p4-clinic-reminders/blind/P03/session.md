# Session P03

The first prompt is the p4-clinic-reminders spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

There's no code in the working directory: no `manage.py`, README or CLAUDE.md. Unless you point me at the repo, I'll take facts about the app from your description and ask you about anything the code would normally settle.

We start with the **Goal** phase: pinning down who the feature is for and why, before any design or slicing.

**t1: Who is the actor, and what is the one reason they want this?** This is my draft:

> As a clinic owner, I need each patient sent an SMS reminder before their appointment, so that fewer patients miss their appointments.

Other reasons I can see:
- (a) fewer no-shows (my pick);
- (b) less receptionist time spent phoning patients;
- (c) patients asked for it.

If two reasons really remain, one of them becomes a second feature. Which reason is it, and is "clinic owner" the right actor?

**t2: Do these out-of-scope lines match what you want?** Strike or reword any of them:
- Patients replying to or confirming by SMS (one-way messages only).
- Reminders by email, push or any channel other than SMS.
- Clinics editing the reminder text themselves.
- Fixing two receptionists booking the same slot. Reminders follow whatever booking exists.

**t3 (exit test): In one sentence, what will be true after this ships that is not true today?** I'm asking for your own words here, not a confirmation of my draft above.

How I've sorted the rest of your list, given my t1 draft:
- Items 1–6 and 8 (the two reminder times, no duplicates, following moves and cancellations, provider per region, failure handling, clinic-by-clinic rollout) are checks on that one capability.
- Item 7 (managers seeing whether reminders work) is also a check, because nobody would want it without reminders.

Your answer to t1 could change that sorting, so I'll revisit it once I have it.

## Turn 1 (owner)

t1: Yes, clinic owner is the right actor, and the one reason is (a), fewer no-shows. Less phoning by receptionists is a nice side effect, not a separate goal.

t2: All four lines are right as written; keep them out of scope.

t3: After this ships, patients at the clinics we've switched on get an SMS the day before and on the morning of their appointment, and it always matches their current booking.

## Turn 2 (session)

Your answer to t3 passes the Goal exit test. This feature changes code, so the architecture phase will run after this one.

**Goal**
> As a clinic owner, I need each patient sent an SMS reminder before their appointment, so that fewer patients miss their appointments.

**Phase 2: Verification.** This phase pins down how we'll know the feature works before we decide how to build it. A "call" below is a decision your prompt or a project rule already settles; you can overturn any of them by replying with its number.

t4 (call): The end-to-end tests are written in Python, because "It is written in Python with Django and Postgres".
t5 (call): Those tests run Django and Postgres for real and stub both SMS providers at their HTTP APIs, because testing__black-box-integration#real-inside-stub-outside.
t6 (call): The tests set up appointments through the existing booking pages over HTTP and trigger sending through a Django management command that does one reminder run, because the session's pick: any scheduler can run it.
t7 (call): The tests judge the result by the SMS each provider stub received, because testing__black-box-integration#enter-through-public-interface.
t8 (call): Each provider has contract tests covering only the calls and answers our code uses, because testing__contract#identify-what-you-use.
t9 (call): The two provider adapters pass one shared compliance suite, because compliance-test-suites#two-implementations-one-contract.
t10 (call): Which reminders are due at a given moment is unit-tested with that moment passed in as data, because time-in-tests#how-tests-get-times (case 1).
t11 (call): The two end-to-end scenarios use a clock the test controls, because time-in-tests#how-tests-get-times (case 3: reminders unfold as time passes).
t12 (call): That clock is handed to the reminder run where the test builds it, and the shipped app has no setting that overrides the time, because time-in-tests#controlled-clock-as-collaborator.
t13 (call): Due times, choosing a provider for a region, and matching reminders to the current booking are tested in unit tests, not end to end, because testing#push-tests-down.
t14 (call): Unit tests are written in Python, because "written in Python with Django".
t15 (call): The unit tests run under pytest with pytest-django, because the session's pick: common Django test harness.

**t16: Do you approve this pair of end-to-end scenarios as the feature's definition of done?**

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

I picked the second scenario by ranking the failures a patient could hit, worst first:
1. A reminder for the old time after a move or cancellation. This is a wrong result the patient acts on, and they turn up on the wrong day.
2. A timeout recorded wrongly, as sent or as failed. Staff are misled, and the patient gets no reminder or two.
3. The same reminder sent twice. Annoying, but no harm done.
4. A reminder sent through the wrong provider. This affects cost and delivery, not the patient.

Failures 2 to 4 become scenarios in the stories whose rules they test, and are checked in unit tests.

**What does each person do with what the feature gives them?** Your answers decide which stories exist.

**t17: What does a patient do next with a reminder SMS?** My pick: they come to the appointment, or phone the clinic to move or cancel it. So the SMS carries:
- the clinic's name;
- the appointment's date and time in clinic time;
- the clinic's phone number.

**t18: What does a receptionist do next with a reminder that failed?** Here a failed reminder means one the provider rejected, or one we couldn't confirm after a timeout. My pick: they phone the patient and fix the number on file. Do they also need to mark the failure as dealt with, so it leaves their list?

**t19: What does a manager do next with the view of whether reminders are working?** My pick: the view has one row per clinic for the last 7 days, showing how many reminders were sent, how many failed and how many are overdue. When failures or overdue reminders rise, the manager tells whoever runs the app. Is one clinic's figures the right level of detail, or do managers need to open individual reminders?

## Turn 2 (owner)

t4–t15: Accepted, no overturns.

t16: Approved. One correction to your ranking: a duplicate reminder is worse than a missed one, because it annoys patients. So when a timeout leaves it unclear whether an SMS went out, don't resend.

t17: Yes, those three items.

t18: Yes. They phone the patient, fix the number, and mark the failure as dealt with so it leaves the list on the clinic's admin page.

t19: One clinic's figures are the right level; managers don't open individual reminders. Show per clinic, per day, how many reminders were due, sent and failed.

## Turn 3 (session)

Your answer to t16 passes the Verification exit test. I've recorded your correction: when a timeout leaves it unclear whether an SMS went out, we don't resend.

**Phase 3: Architecture.** First the decisions your prompt, your answers or the project's rules already settle. Overturn any of them by replying with its number.

t20 (call): The feature adds two capabilities, sending appointment reminders and sending SMS through providers, because domain-first-packaging#identify-domains applied to "Each patient gets a reminder" and "Reminders go out through the right provider".
t21 (call): The staff failure list and the manager figures belong to the reminders capability, because "Managers can see whether reminders are working".
t22 (call): Neither capability imports the other, and the reminder run coordinates the two, because domain-first-packaging#no-sibling-domain-imports.
t23 (call): Provider responses are translated into the SMS capability's own outcomes where they enter it, because failure-identity#translate-at-entry.
t24 (call): Deciding which reminders are due is a pure function of the appointment, the clinic's time zone, the reminders already recorded and the current moment, because compute-or-coordinate#logic-apart-from-collaborators.
t25 (call): Choosing a provider is a pure function of the patient's region and the routing table, because compute-or-coordinate#logic-apart-from-collaborators.
t26 (call): The reminder run is handed the clock, the booking code, the reminder store and the SMS sender ready to use, rather than creating them itself, because testing__unit#collaborators-received-set-up.
t27 (call): The booking code stays the one owner of appointments, because boundary-communication#single-owner.
t28 (call): Reminders read appointments only through a function the booking code exposes, never through its tables, because boundary-communication#remove-back-doors.
t29 (call): The reminders capability owns the reminder records, and the admin pages change them only through it, because boundary-communication#single-owner.
t30 (call): Each run reads every appointment's current time, rather than booking announcing each change, because the session's pick: bulk moves need no extra code; not booking events: rewrites the booking code.
t31 (call): Reminder history is stored as rows in a Postgres table that are only ever added to, never changed, because the session's pick: Postgres already runs.
t32 (call): A run records that it is about to send before it calls the provider, because design-for-replay#act-only-after-stored.
t33 (call): After the provider answers, the run records the outcome as a second row, because design-for-replay#outside-effect-once-per-event.
t34 (call): An attempt with no recorded outcome counts as unclear and is never sent again, because t16.
t35 (call): The database refuses a second attempt for the same appointment, reminder kind and appointment time, so two overlapping runs cannot both send, because "A patient never gets the same reminder twice".
t36 (call): Appointment times are kept as local date and time plus the clinic's time zone name, because utc-computation#utc-unless-one-zone-matters.
t37 (call): The morning reminder is worked out in the clinic's time zone, because "at 08:00 on the day of the appointment, in the clinic's local time".
t38 (call): The day-before reminder is due 24 elapsed hours before the appointment, even across a daylight-saving change, because "a reminder 24 hours before their appointment".
t39 (call): The manager figures count each reminder on the clinic's local date of its due time, because utc-computation#utc-unless-one-zone-matters.
t40 (call): Each slice ships as its own deploy and can be rolled back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
t41 (call): Sending is controlled by a per-clinic switch that starts off, because "We roll this out clinic by clinic".
t42 (call): The switch is named `sms_reminders`, and on means reminders go out for that clinic, because flag-your-changes#name-and-classify-flag.
t43 (call): Clinics are switched on a few at a time, and more are added while their figures stay healthy, because flag-your-changes#activate-progressively.
t44 (call): Each run logs one structured event per reminder it decides on, and counts how many reminders are overdue, because dont-fly-blind#vanity-metrics.
t45 (call): The reminders code exposes only what the reminder run, the booking pages and the admin pages call, because intentionally-public#default-unexported.
t46 (call): The reasoning behind the design is kept once, in the markdown file this session writes, because say-it-once#feature-reasoning-in-design-doc.
t47 (call): There is a slice 0, a reminder run that only logs that it ran, because thin-vertical-slice#needs-slice-zero (this is the app's first scheduled job).

Once you've answered the questions below, I'll send how the feature is cut into slices, what each capability exposes and what it's named in code, and the decision on whether the two providers share code.

**Questions.** Each needs your answer.

**Names**

**t48: What do we call the reminders capability?**
- `reminders`: your own word. It could be mistaken for to-do reminders for staff.
- `appointment_reminders`: exact, but long.
- `patient_notices`: leaves room for move and cancel notices (see t59). It suggests more kinds of message than exist today.
- `reminder_schedule`: stresses planning. It hides that this code also tracks failures.

I recommend `reminders` (domain-first-packaging#name-for-domain).

**t49: What do we call the SMS capability?** Its job is choosing the provider and handing it the message.
- `sms_dispatch`: stresses routing a message out.
- `sms_delivery`: suggests we track delivery to the phone, which we don't.
- `messaging`: suggests email or chat as well.
- `texting`: plain, but vague about the providers.

I recommend `sms_dispatch` (domain-first-packaging#name-for-domain).

**Facts I'd normally read from the code**

**t50: What can start a scheduled run on your hosting platform?**
- (a) Its scheduler running a management command every 5 minutes. This is my pick.
- (b) A second, always-running worker process.
- (c) Something else.

**t51: Is there already code that calls the two SMS providers?** If so, where is it, and what does it send today?

**t52: Does either provider accept a reference that makes it drop a repeated send?** This is often called an idempotency key. If one does, a send that timed out could be retried safely. My pick: assume neither does unless you know otherwise.

**t53: Do we read delivery reports (sent to the handset or failed later) back from the providers?** My pick is no: we rely only on the provider's immediate answer of accepted, rejected or timed out.

**Domain decisions**

**t54: What decides a patient's region?**
- (a) The country code of their mobile number. This is my pick.
- (b) The clinic's country.

**t55: Who changes which provider a region uses, and where?** My pick: your team, in the Django admin, with the change applying from the next run.

**t56: Until when is a missed reminder still worth sending?** A reminder can be missed because the patient was booked less than 24 hours ahead or because a run didn't happen. My pick: send it if it is at most 2 hours past its due time and the appointment hasn't started. Otherwise skip it, and don't count it as due.

**t57: What happens to the morning reminder when the appointment starts before 08:00?** My pick: no morning reminder.

**t58: Does a moved appointment get both reminders again for its new time, even if they already went out for the old time?** My pick is yes.

**t59: What does "patients are not left with a wrong impression of what was sent" mean?**
- (a) If a reminder already went out for an appointment that is then moved or cancelled, the patient gets an SMS saying so. This is my pick.
- (b) Staff screens never show "sent" for a send whose outcome is unclear.
- (c) Both.
- (d) Something else.

**t60: When a receptionist fixes a rejected number, is the reminder sent again?** My pick: yes, if it is still within the window from t56.

**t61: Which provider failures mean the SMS definitely didn't go out, so we retry on the next run?** My pick:
- Retry when the request never reached the provider (connection refused or DNS failure).
- Retry when the provider explicitly says "rate limited" or "try later".
- Treat every other failure after the request left as unclear, and don't resend.

**t62: What happens when a patient has no mobile number on file?** My pick: no reminder is sent, and the appointment goes on the clinic's failure list as "no number".

**t63: Can a patient opt out of SMS reminders?** This affects consent rules in some countries.
- (a) Yes, with a per-patient tick box set by staff.
- (b) Not in this feature.

Which one?

**t64: What language is the SMS in?** My pick: the clinic's language, using a fixed text we write per language. Do clinics have a language setting today?

**t65: How does the per-clinic switch work?** Three parts:
- (a) Once every clinic is on, is the switch removed (a rollout switch), or kept so a clinic can turn reminders off (a long-lived setting)?
- (b) Who flips it? My pick: your team, in the Django admin.
- (c) When a clinic is switched on, do appointments already booked get reminders? My pick: yes, every future appointment does.

**t66: Who is alerted when runs stop or reminders become overdue, and through what?** My pick: your team, through the hosting platform's existing alerting.

**t67: Who can see each page?**
- The failure list: my pick is only the staff of that clinic.
- The manager figures: a clinic's managers see only their own clinic, or someone sees every clinic? Which is it?

**t68: What should the design and stories file be called?** My pick: `docs/sms-reminders.md`.

## Turn 3 (owner)

t48: Your call, tell me what you pick and why.

t49: Your call, tell me what you pick and why.

t50: (a). The platform's scheduler can run a management command every 5 minutes.

t51: No. Nothing in the app calls either provider yet. We only have the accounts.

t52: Neither does, as far as I know, so assume neither.

t53: No. Rely only on the immediate answer.

t54: (a), the country code of the mobile number.

t55: Yes, our team, in the Django admin, applying from the next run.

t56: Yes to the 2-hour window when a run is missed. But an appointment booked less than 24 hours ahead gets only the 08:00 reminder, if that is still ahead. Never send it a late day-before reminder.

t57: Agreed, no morning reminder.

t58: Yes.

t59: (c), both.

t60: Yes, if it is still within the window.

t61: Agreed. A duplicate is worse than a missed reminder, so when in doubt, don't resend.

t62: Agreed.

t63: (a), a per-patient tick box set by staff.

t64: The SMS language isn't decided yet. Leave it to the project's rules or a later decision.

t65: (a) Long-lived setting, so a clinic can turn reminders off. (b) Yes, our team, in the Django admin. (c) Yes, every future appointment. The Lisbon clinics go first.

t66: Agreed, our team, through the platform's alerting.

t67: The failure list is for that clinic's staff only. A clinic's managers see only their own clinic's figures. Our team sees every clinic.

t68: Put the design and the stories in one markdown file. The name is your call, tell me what you pick and why.

## Turn 4 (session)

Taking the items you handed back first, then the decisions your answers settle. One part of your answers brings a new kind of output into scope, the move and cancel notices from t59 (c), so there are four new questions at the end.

**Items you handed back**

t69 (call): The reminders capability is named `reminders`, because the session's pick, owner deferred: your own word, and the move and cancel notices exist only to correct reminders.
t70 (call): The SMS capability is named `sms_dispatch`, because the session's pick, owner deferred: it chooses a route and hands the message over, and we don't track delivery to the phone (t53).
t71 (call): The file is `sms-reminders.md` in the working directory, because the session's pick, owner deferred: it names the feature, and this directory has no docs folder.
t72 (call): Each clinic gets a language setting, edited by your team in the Django admin, and the SMS uses your team's text for that language, because the session's pick, owner deferred: this leaves which languages to offer for later.
t73 (call): A clinic can't be switched on until its language has a text, because t72.

**Calls your answers settle**

t74 (call): The scheduler runs the management command `send_reminders` every 5 minutes, because t50.
t75 (call): That command is a coordinating layer that calls both `reminders` and `sms_dispatch`, because domain-first-packaging#no-sibling-domain-imports.
t76 (call): Each provider gets its own adapter behind one sender interface, with no shared base code, because earned-abstraction#keep-duplication-under-three.
t77 (call): For each appointment, the booking code exposes its current local time, its status, its patient's number and opt-out, and when it got its current time, because t56.
t78 (call): A reminder is due only if its due time came after the appointment got its current time, because t56.
t79 (call): A due reminder is sent up to 2 hours late if the appointment hasn't started, and is otherwise skipped and not counted as due, because t56.
t80 (call): An appointment moved less than 24 hours before its new time gets no day-before reminder, because t56 and t58.
t81 (call): A patient's region is the country code of their mobile number, because t54.
t82 (call): The opt-out tick box is on the existing patient record, which the existing patient code keeps owning, because boundary-communication#single-owner.
t83 (call): An opted-out patient has no reminders due, so they appear neither in the figures nor on the failure list, because t63.
t84 (call): This call replaces t35. Each send attempt for a reminder carries a sequence number, and the database refuses a second attempt with the same number, because t60 and t61 allow a new attempt after a rejection or after a send that definitely didn't go out.
t85 (call): A new attempt is allowed only after a rejection followed by a changed number (within the window), or after a send that definitely didn't go out, because t61.
t86 (call): This call replaces t45. `reminders` exposes only what the run and the admin pages call, because intentionally-public#default-unexported.
t87 (call): The function that returns the sends due now is `reminders.due_messages`, because domain-first-packaging#exports-extend-package-name.
t88 (call): `reminders.History` records attempts and outcomes and answers the failure list and the figures, because be-your-name#overloaded-names (one job: the reminder record).
t89 (call): The kinds of message are named in `reminders.Kind`: day-before, morning, moved notice and cancelled notice, because domain-first-packaging#exports-extend-package-name.
t90 (call): `sms_dispatch.send` takes a number and a text and returns an `sms_dispatch.Outcome`, because domain-first-packaging#exports-extend-package-name.
t91 (call): The four outcomes are sent, rejected, unclear and not sent, because t61.
t92 (call): The admin-edited table of which provider each region uses is `sms_dispatch.Route`, because t55.
t93 (call): The per-clinic switch is long-lived configuration that stays after rollout, because t65.
t94 (call): The failure list shows rejected numbers, unclear sends and missing numbers, because t18, t61 and t62.
t95 (call): An alert fires when no run has finished for 15 minutes or any reminder is overdue, sent through the hosting platform to your team, because t66.
t96 (call): Notices follow the reminders' rules: never resent when unclear, and listed on the failure list when they fail, because t61.
t97 (call): The feature is cut so that each part your prompt or answers name is its own vertical slice, because thin-vertical-slice#one-slice-not-split (case 1).
t98 (call): Slice 1, the walking skeleton, is the day-before reminder through the Europe provider, behind the clinic switch, because t65 (the Lisbon clinics go first).
t99 (call): Lisbon clinics run on the `Europe/Lisbon` clock, so the slice 1 scenarios use it, because t65.

**The cut.** Every slice is vertical except slice 0. Nothing was cut for size, so no size reasons apply.
- Slice 0: the scheduled run that only logs, with an alert for a run that hasn't happened.
- Slice 1: the day-before reminder through the Europe provider, behind the clinic switch, never sent twice.
- The 08:00 reminder.
- The rest-of-world provider.
- Changing which provider a region uses.
- A cancelled appointment gets no reminders.
- A moved appointment, single or in bulk, gets reminders for its new time.
- A patient reminded for an old time is told of the move or cancellation.
- A rejected number goes on the failure list, and is resent once it's fixed.
- An unclear send goes on the failure list and is never resent.
- A patient with no number goes on the failure list.
- Staff mark a failure as dealt with.
- A send that definitely didn't go out is retried.
- The manager figures.
- The per-patient opt-out.

**New questions**

**t100: What does a patient do next with a move or cancel notice?** My pick: they come at the new time, or not at all, and phone the clinic if the new time doesn't suit. So the notice carries:
- the clinic's name;
- the old date and time;
- the new date and time, or "cancelled";
- the clinic's phone number.

**t101: Which earlier sends trigger a notice?**
- When the earlier reminder's outcome was unclear: my pick is yes, send the notice. If the reminder arrived, the notice corrects it; if it didn't, the notice still tells the truth.
- When it was rejected: my pick is no, because the patient got nothing.

**t102: When does a notice go out?**
- (a) At the next run, at any hour. This is my pick, because staff move appointments during opening hours.
- (b) Held overnight until 08:00 clinic time.

**t103: In the manager figures, where does an unclear send count?**
- (a) As failed, because it wasn't confirmed. This is my pick.
- (b) As sent.
- (c) In a fourth column of its own.

## Turn 4 (owner)

t100: Agreed. The notice carries the clinic's name, the old date and time, the new date and time or "cancelled", and the clinic's phone number.

t101: Agreed. Send the notice when the earlier reminder's outcome was unclear. Don't send one when it was rejected.

t102: (a), at the next run.

t103: (a), count it as failed.

## Turn 5 (session)

I've written the design and 16 stories (0–15) to `sms-reminders.md` in the working directory. Each design decision is in a table with who decided it: the strategy step cited, your answer by thread number, or "the session's pick". Please review the stories before anything is filed; you're the one who will see what the session missed.

**Calls added while drafting.** These were needed to make the stories complete. Overturn any of them by its number.

t104 (call): A provider call times out after 10 seconds, because the session's pick: well under the 5-minute run.
t105 (call): Opted-out patients get no SMS of any kind, notices included, because t63.
t106 (call): A reminder still not sent when its window closes goes on the failure list as "not sent" and counts as failed, because "staff can find out".
t107 (call): A reminder counts once in the figures, by its last outcome, because t19.
t108 (call): A reminder for a patient with no number counts as due and failed, because t62.
t109 (call): A reminder is overdue, and triggers the alert, when it fell due more than 15 minutes ago and has no attempt, because the session's pick: three missed runs.
t110 (call): Country codes without a route of their own use a default route to the rest-of-world provider, because "one for Europe and one for the rest of the world".
t111 (call): The SMS texts per language live in a table your team edits in the Django admin, because the session's pick: no deploy to fix wording.
t112 (call): "Receptionist" and "manager" are the app's existing per-clinic roles, because "Receptionists book patients" and "Managers can see".
t113 (call): An appointment starting at 08:00 gets no morning reminder, because t79 (the appointment has already started).

**Changes from the cut I listed earlier:**
- "Rejected number on the list, resent once fixed" is now two stories: "Show staff a reminder the provider rejected" and "Resend a rejected reminder once staff fix the number". Each half can ship and be checked on its own.
- "A send that timed out is never resent" moved into slice 1, because slice 1 can't safely ship without it.

**Things I couldn't do or check:**
- **No code to read.** The working directory has no app code, so the stories describe the booking pages, the bulk move, the patient page and the roles from your description. The implementer has to find them in the repo. If any of them is missing there, that's a gap to bring back to you, not something to guess.
- **Two steps break the one-thing-per-step rule.** The opening Given of the first figures scenario packs six reminders into one step. The bulk-move Givens also fold each booking into the patient step. Both are worth splitting before filing.
- **The workflow:feedback pass didn't run.** I have no way to load that skill here, so there's no counts line for it.

**How the work can be split.** Once slice 1 lands, three lanes can run in parallel:
- the provider lane (stories 3 → 4);
- the due-time lane (2 → 5 → 6);
- the failure-list lane (8 → 9 → 11).

Every story that changes `reminders.due_messages` is serial with the others that do, even across lanes. The dependency summary at the end of the file shows the full graph.

## Turn 5 (owner)

DONE

