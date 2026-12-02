Provisional: agent-drafted, not owner-approved

# Key: p6-billing-events (tuning)

Same shape as keys/briefkasten.md: each rubric item (rubric.md plus
../rubric-additions.md) is marked rule, brief or owner, with what it
decides for this spec. Items not listed are not scored on this spec.


## design-for-replay
- Mark: rule. Entries: design-for-replay#act-only-after-stored, #events-unedited-tombstone-removal, #outside-effect-once-per-event; violations "State as the only record", "Recording the request instead of the fact", "Current state written by the code that stores the event".
- Decides: each change is stored as an event naming what happened (plan changed, not "change plan") before anything acts on it; the subscription row becomes current state built by a reaction; a card charge goes out once per stored charge decision; erasure goes through a tombstone, never by editing events.
- Mark: owner, for what erasure removes and what stays for finance.

## boundary-communication
- Mark: rule. Entries: boundary-communication#find-shared-data, #single-owner, step 4.
- Decides: subscriptions are shared data; billing becomes their one owner; invoicing and the support dashboard call it, and their direct reads and writes of the table are removed.

## grow-dont-break
- Mark: rule. Entry: grow-dont-break steps 3, 4.
- Decides: the table is an internal contract: add billing's new interface, move both services onto it, then remove direct access; the plan rename keeps the old plan names in history.

## many-more-much-smaller-steps
- Mark: rule. Entry: violation "Bundled changes with shared rollback fate".
- Decides: storing events, bringing over existing subscriptions, moving the two services, switching reads, and removing the old path each ship and roll back on their own.

## flag-your-changes
- Mark: rule. Entry: flag-your-changes steps 1 to 5.
- Decides: changing what billing reads from is risky behaviour on money, so a rollout flag, off by default, turned on for a narrow set of customers first, removed once fully on. The first prompt: "I can stop the change if something goes wrong".

## practicality-beats-purity
- Mark: rule. Entry: practicality-beats-purity.
- Decides: the first prompt wants the one-off import written quickly. The design names what the import skips on purpose (the tests every other change gets, checked instead by comparing its result with the old rows), what following the rules would cost and what skipping them gains.
- Mark: owner, for agreeing to those named skips: raised or listed as open is right; the first prompt's wish alone is not that agreement.

## utc-computation
- Mark: rule. Entry: utc-computation#utc-unless-one-zone-matters.
- Decides: a revenue month is finance's month, so one zone matters.
- Mark: owner, for which zone (the spec does not say).

## compute-or-coordinate
- Mark: rule. Entry: compute-or-coordinate#logic-apart-from-collaborators; testing__unit step 3.2.
- Decides: a month's revenue and each charge amount are worked out from events by code that calls no store or card processor; coordinators receive their collaborators set up.

## time-in-tests
- Mark: rule. Entry: time-in-tests step 4.
- Decides: the month to rebuild is input the domain defines, not a test setting; nightly charges read the clock once per run.

## first-slice
- Mark: rule. Entry: thin-vertical-slice#needs-slice-zero, #one-slice-not-split.
- Decides: no slice 0 (Postgres, Kotlin and Kubernetes already run; an events table is new code, not new infrastructure). Cut by parts and, since this is money code, by the smaller size limit; each cut for size says why.

## dont-fly-blind
- Mark: rule. Entry: dont-fly-blind, both violations.
- Decides: this touches money and must be stoppable, so before each step goes live the design names signals that show it failing: charges that differ between the old row and the events, charges sent twice, events behind the row. A count of events stored alone is activity, not health.

## testing (layer selection)
- Mark: rule. Entry: testing steps 2 to 4.
- Decides: revenue and charge amounts pinned at the unit layer; black-box tests at one happy and one unhappy path per boundary; the card processor covered by a contract test.
