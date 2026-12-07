Provisional: agent-drafted, not owner-approved

# Key: p2-vendor-stream (held out)

Same shape as keys/briefkasten.md: each rubric item (rubric.md plus
../rubric-additions.md) is marked rule, brief or owner, with what it
decides for this spec. Items not listed are not scored on this spec.
Held out: no skill change may be made after reading its transcripts.

## domain-first-packaging
- Mark: rule. Entry: domain-first-packaging#identify-domains, #name-for-domain, step 6.
- Decides: parts named for the jobs: taking in supplier changes, pricing, the part catalogue staff and customers read; none named for a technical role (queue, http, db). The vendor's queue client is wrapped at the edge of the intake part, so no vendor type reaches the others.

## compute-or-coordinate
- Mark: rule. Entry: compute-or-coordinate#logic-apart-from-collaborators, #mapping-holds-no-business-rules.
- Decides: the charged price (margin, rounding, daily rate) and "latest vendor change time wins" are worked out by code that touches neither the queue nor the store. Turning a vendor message into the system's own change holds no pricing rule.

## boundary-communication
- Mark: rule. Entry: boundary-communication#find-shared-data, #single-owner.
- Decides: a part's current price and stock is written by one part only; the staff tool and the public API read it through that part.

## design-for-replay
- Mark: rule. Entries: design-for-replay#act-only-after-stored, #outside-effect-once-per-event, violation "Current state written by the code that stores the event".
- Decides: the vendor deletes a message once it is acknowledged, so each change is stored as an event first (here the change itself, since nothing else keeps it), then current state is updated by a reaction, then the message is acknowledged. A redelivered message is recognised and stores nothing new. Staff history is read from the stored changes.
- Mark: owner, for what identifies a duplicate (the spec names no message id) and what happens to a message that cannot be read. Raised or listed as open: right.

## utc-computation
- Mark: rule. Entry: utc-computation#utc-unless-one-zone-matters.
- Decides: vendor times are kept as instants in UTC. "Out of stock today" is a staff working day, so one zone matters: the staff's.
- Mark: owner, for which zone the staff day and the daily rate's day use (the spec does not say).

## scrub-on-entry
- Mark: rule. Entry: scrub-on-entry steps 1 to 6.
- Decides: the vendor message is the entry; acted-on fields are part number, price, currency, quantity and both times; any other field is dropped. Quantity zero or more (an item can be out of stock), a known currency; which prices are valid is a domain rule the spec does not state, so asking it, or stating it from the owner's answer, is right. A bad message is refused whole with every violation named.
- Mark: owner, for where a refused message goes (the queue has no caller to answer).

## testing__contract
- Mark: rule. Entry: testing__contract steps 1 to 3.
- Decides: both directions. Consumer of the vendor's queue: tests cover only the fields used, against a stand-in. Provider of v1 to customers the team does not control: v1's current behaviour is pinned by tests that block a change breaking it.

## grow-dont-break
- Mark: rule. Entry: grow-dont-break steps 1, 2, 5.
- Decides: the charged price and availability are added (new fields or a new endpoint), an additive change to an external contract. The first prompt already says "Existing v1 calls must keep working exactly as they do today", so that part is brief; the rule part is classing the change as additive and adding beside v1.

## flag-your-changes
- Mark: rule. Entry: flag-your-changes step 1.
- Decides: no code flag when v1's existing values stay as they are; the new API data is opt-in for customers and the staff view can be gated in the tool. When the owner's answer has a field v1 already returns now come from the feed, that switch changes existing behaviour, and a code flag on it is required (step 1) (changed at cp-7: majordomo, from bs-cgh's goal sentence).

## dont-fly-blind
- Mark: brief for the lag and stopped signals (first prompt: "Staff can see how far behind the feed is, and whether it has stopped."). Rule, a small part: lag and failures are measured as health (such as time from the vendor's send to stored, or refused messages), not as a count of messages processed.

## first-slice
- Mark: rule. Entry: thin-vertical-slice#needs-slice-zero, #slice-zero-wires-only, #one-slice-not-split.
- Decides: slice 0, because the codebase has never read from the vendor's queue (the first prompt states the fact, "We have never used the vendor's delivery method"; the decision is the rule's): a message is received, logged and acknowledged, no business work, run before the feed goes live so no real change is lost. Then one vertical slice per part usable apart (staff view, search, public API price, lag signal).
- Mark: owner, for which slice comes first after slice 0.

## time-in-tests
- Mark: rule. Entry: time-in-tests steps 1, 2.
- Decides: "more than five minutes behind" and "has stopped" are decisions given the current time (step 1.1): the instant is read once per check and passed in, and tests pass fixed instants.

Changed at cp-5 (2026-12-03), cause (a), blind-checked: "price above zero" is not in the spec and scrub-on-entry does not decide which values are valid. The P2 runs' scrub-on-entry failures stand on their other grounds (no source cited, unknown fields not dropped, one reason per message).
