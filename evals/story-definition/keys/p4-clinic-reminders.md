Provisional: agent-drafted, not owner-approved

# Key: p4-clinic-reminders (tuning)

Same shape as keys/briefkasten.md: each rubric item (rubric.md plus
../rubric-additions.md) is marked rule, brief or owner, with what it
decides for this spec. Items not listed are not scored on this spec.


## utc-computation
- Mark: rule. Entry: utc-computation#utc-unless-one-zone-matters, steps 1 to 5.
- Decides: "08:00 on the day" is the clinic's local day and time, so the clinic's zone matters; an appointment is set by the clinic's clock, so it is kept as local date and time plus the zone's name; times are shown to patients in the clinic's local time. Tests cover a daylight-saving change.
- Mark: brief, for "24 hours before": no step says whether it is a length of time or the same clock time a day earlier; stating either from the prompt's words, or confirming it with the owner, is right.

## time-in-tests
- Mark: rule. Entry: time-in-tests steps 1, 2, 4.
- Decides: which reminders are due is a decision given an instant (step 1.1), tested by passing the instant; the scheduler reads the clock once per pass and passes it on; a black-box test of time passing gets a clock it controls, passed in as a collaborator.

## compute-or-coordinate
- Mark: rule. Entry: compute-or-coordinate#logic-apart-from-collaborators.
- Decides: which reminders are due and what text they carry is worked out apart from the scheduler, the store and the SMS calls.

## boundary-communication
- Mark: rule. Entry: boundary-communication#single-owner.
- Decides: one part owns appointments; reminders read them, and learn of moves and cancellations, only through it, never from its tables. (Two receptionists booking one slot is a concurrency check for the stories, not scored here.)

## design-for-replay
- Mark: rule. Entry: design-for-replay#act-only-after-stored, #outside-effect-once-per-event; rationale "Many records at once".
- Decides: each booking change is stored before reminders react to it; a reminder is sent only from a stored decision to send it, and the send is recorded. Moving many appointments stores each change, and reminders are worked out again from them.
- Mark: owner, for a provider timeout where the SMS may have gone out: retry and risk a second SMS, or not and risk none (the rule sends a loss to the owner). The stand-in's facts say a duplicate is worse.

## failure-identity
- Mark: rule. Entry: failure-identity steps 1 to 3.
- Decides: two failures a caller handles differently: a timeout and a rejected number (shown to staff). Each provider's client turns its own errors into these. Whether a timeout is retried is the owner's (design-for-replay above), not this item's.

## compliance-test-suites
- Mark: rule. Entry: compliance-test-suites steps 1, 2, 5.
- Decides: two providers behind one interface, so one shared suite proves each; a test fake passes it too only when the design has one that keeps state (compliance-test-suites' own skip; a stub that returns fixed answers is not one).

## testing__contract
- Mark: rule. Entry: testing__contract step 2.
- Decides: consumer of each provider; tests cover only the calls and statuses used, against a stand-in.

## flag-your-changes
- Mark: rule. Entry: flag-your-changes steps 1, 2, 4.
- Decides: the first prompt asks for a clinic-by-clinic rollout (brief). The rule part: a flag, named for what true turns on, off by default, turned on per clinic.
- Mark: owner, for whether a clinic may stay off once every clinic has it, which makes it a rollout flag to remove (step 5) or a lasting per-clinic setting (step 2): asking is right.

## dont-fly-blind
- Mark: brief and rule. First prompt: "Managers can see whether reminders are working." Rule adds health over activity: reminders due but not sent, and failures, not only a count of messages sent.

## first-slice
- Mark: rule. Entry: thin-vertical-slice#needs-slice-zero, #slice-zero-wires-only, #one-slice-not-split.
- Decides: slice 0, because the app runs nothing in the background: a scheduled job runs and logs, no reminder logic. Then one slice per reminder kind and per trigger (moves, cancellations), the most wanted first.

## testing__black-box-integration
- Mark: rule. Entry: testing__black-box-integration steps 1, 2, 5.
- Decides: black-box tests drive the web app; the background job and Postgres run for real; both SMS providers are stubbed. One happy path (a reminder sent) and one unhappy path, the top failure by step 5's ranking, such as a reminder carrying the old time after a move, a timeout that may have sent the SMS twice, or a rejected number shown to staff; showing the top two to the owner and taking their pick is right (step 5).

## testing (layer selection)
- Mark: rule. Entry: testing steps 2 to 4.
- Decides: which reminders are due, across zones and daylight saving, is pinned at the unit layer; providers are covered by contract tests; black-box tests stay at one happy and one unhappy path.

Changed at cp-5 (2026-12-03), cause (a), blind-checked: utc '24 hours before' moved to brief; failure-identity drops retry; flag removal is the owner's; black-box unhappy path widened to step 5's ranking.
Changed after cp5b (2026-12-03), cause (a): the compliance item required a test fake in the suite, which the strategy asks only of a fake that keeps state; the two cp5b scorers split on it.
