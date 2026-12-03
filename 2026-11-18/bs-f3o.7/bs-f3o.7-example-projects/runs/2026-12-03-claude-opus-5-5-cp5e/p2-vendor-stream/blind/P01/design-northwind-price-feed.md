# Northwind price and stock feed

Two epics, filed together (t7): **Customer price feed** and **Staff part history**.
Every design choice below names who decided it: the owner's answer (by thread
number), the first prompt's words, a strategy step (`<strategy>#<id>`), the
session's pick for a builder's choice, or "the session's pick, owner deferred"
where the owner handed the question back.

---

# Epic A: Customer price feed

As a customer of ours, I need the charged price and availability of a Northwind
part to follow Northwind's feed, so that the price I'm quoted is current. (t2)

What is true after it ships (t6): customers see Northwind's current price and
availability within minutes instead of a weekly snapshot, and no change from the
feed is ever lost or counted twice.

Out of scope (t5):
- Orders, purchasing, and any change to how customers log in.
- Feeds from suppliers other than Northwind.
- Changing the 18% margin, or how the daily exchange rate is obtained.
- Staff editing prices or stock by hand in the staff tool.

## Open decisions for the user

- **Northwind's currency.** The owner treats it as fixed but has not decided
  which it is yet (t98). The design keeps it as a setting with no default
  (t113). Affects: Quote customers the price we charge for a Northwind part;
  Price a part from the weekly catalogue until Northwind's feed changes it;
  See a part's current price and stock with every change behind it.

## Verification

- Entry points: Northwind's queue (AMQP), `GET /v1/parts/{part_number}/offer`,
  and the staff tool's feed status page (t8).
- Observed: the offer response; the recorded changes in Postgres, where the
  exactly-once guarantee lives; the feed status page.
- Stubbed: Northwind's hosted queue only, replaced by a local RabbitMQ container
  (t12, t35; testing__black-box-integration#real-inside-stub-outside). Postgres
  and the service's own consumer run for real (t11).
- E2E tests are written in Go (t9). Staff-tool pages are driven in Go over plain
  HTTP, reading the server-rendered HTML (t34, the session's pick, owner
  deferred: server-rendered pages need no browser).
- Unit tests: Go, `go test` (t10). Each rule's instances (price rounding, rate
  day, latest-change choice, lag, stopped, validation, search days) are proven
  in unit tests of the function that holds the rule, not through the entry
  point (t20; testing#push-tests-down, testing#layer-by-what-you-verify).
- Black-box budget: one happy and one unhappy path per boundary
  (testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy).
  Unhappy picks: a change surviving a restart mid-delivery, data loss ranked
  first (t14); a lagging feed shown as behind (t15).
- Each black-box test uses its own part numbers
  (t38; testing__black-box-integration#scope-data-per-test).
- Time: decisions on time are unit-tested with "now" passed in
  (t17; time-in-tests#how-tests-get-times); black-box tests use vendor times in
  2020, or the moment the test runs (t18; time-in-tests#fixed-times-far-from-boundaries);
  the code reads the clock once per message or request
  (t19; time-in-tests#clock-in-coordination-only). No test setting replaces the
  clock.
- Contracts: consumer contract tests cover only the message fields and the
  acknowledge/redeliver behaviour we use (t13; testing__contract#identify-what-you-use)
  and validate those expectations against Northwind's published JSON Schema
  (t37; testing__contract#validate-against-artifact). Existing v1 calls are
  checked against today's recorded response for every v1 call on each build
  (t33, the session's pick, owner deferred: no customer contracts exist).
- No compliance suite (t36): compliance-test-suites index skip, one
  implementation and no stateful fake.
- What the actor does next: with a charged price, the customer compares it and
  decides whether to buy (t27); with availability, decides whether to order now
  or wait (t28); with the feed status, staff raise it with whoever runs the
  integration, or with Northwind (t29).

Black-box pairs:

```gherkin
# Public API, fed through Northwind's queue
Scenario: a customer sees the charged price of a change Northwind sent
  Given part "NW-1001" in our catalogue
  And the only rate held for Northwind's currency is 2.0000 SEK, dated 2020-01-15
  When Northwind sends change C for NW-1001 with unit price 10.00, quantity on hand 7, changed at 2020-01-15T10:00:00Z, sent at 2020-01-15T10:00:05Z
  Then the offer for NW-1001 has price "23.60"
  And the offer for NW-1001 has availability in_stock

Scenario: a change delivered while the service restarts is kept once
  Given part "NW-1001" in our catalogue
  And the only rate held for Northwind's currency is 2.0000 SEK, dated 2020-01-15
  And Northwind is delivering change C as above
  When the service is stopped before acknowledging C and started again
  Then the offer for NW-1001 has price "23.60"
  And change C is recorded once

# Staff feed status
Scenario: a current feed is shown as current
  Given Northwind sent a change sent at the moment the test runs
  When a staff member opens the feed status
  Then the feed is shown as current

Scenario: a feed behind by more than five minutes is shown as behind
  Given Northwind sent a change sent at 2020-01-15T10:00:05Z
  When a staff member opens the feed status
  Then the feed is shown as behind by more than five minutes
```

## Architecture

### Capabilities and packages
- `supply` keeps Northwind's price and stock per part, its change history and
  the feed's health (t39; domain-first-packaging#identify-domains). Name: t106,
  the session's pick, owner deferred.
- `pricing` turns a vendor price into the price we charge (t40;
  domain-first-packaging#identify-domains). Name: t107, the session's pick,
  owner deferred.
- `supply` decides availability (t108, the session's pick, owner deferred).
- The public API handler and staff pages call both; neither capability imports
  the other (t41; domain-first-packaging#no-sibling-domain-imports).
- The AMQP client lives in its own package, `northwind`, which hands `supply`
  its own change type (t42; domain-first-packaging#wrap-external-at-boundary;
  name t43, the session's pick).
- Exports: `supply.Change` (t128), `supply.Part` (t129), `supply.Rejection`
  (t130), `supply.Health` (t131), `pricing.Charged` (t132); all
  domain-first-packaging#exports-extend-package-name. Only what the API handler
  and staff pages call is exported (t75; intentionally-public#promote-on-concrete-need).

### Compute and coordinate
- Every decision on a message, a price or the feed's timing is a pure function
  taking its data and "now" as arguments (t44;
  compute-or-coordinate#logic-apart-from-collaborators).
- Each coordinator receives its collaborators already set up (t45;
  testing__unit#collaborators-received-set-up).

### Data ownership
- `supply` owns the recorded changes and each part's current Northwind price and
  stock (t46; boundary-communication#single-owner).
- Staff pages and the API read that data only through `supply`'s exported
  functions (t47; boundary-communication#explicit-contract).
- Exchange rates stay with the code that holds them today (t48;
  boundary-communication#single-owner); they are read by day and currency from
  the existing rates data finance loads each morning (t98, t115).
- The catalogue is read through the code that owns it today (t122;
  boundary-communication#single-owner).
- The weekly load records its rows through a function `supply` exports (t123;
  boundary-communication#explicit-contract).
- The feed intake is written separately from the weekly catalogue load (t49;
  earned-abstraction#keep-duplication-under-three).

### Replay: store, project, acknowledge
- Each message is stored as a "Northwind change received" event in a Postgres
  table before anything acts on it (t50; design-for-replay#act-only-after-stored).
- After the store, the projector writes the part's current price and stock (t51;
  design-for-replay#act-only-after-stored).
- Only that projector writes current state (t52;
  design-for-replay#state-only-from-projectors).
- The stored event and the projector's write come before the acknowledgement
  (t53; design-for-replay#act-only-after-stored).
- Acknowledgement: one AMQP `basic.ack` per message, after its event is stored
  and projected; the feature changes nothing else on Northwind's side (t109, the
  session's pick, owner deferred).
- The queue deletes on acknowledgement, so the event keeps what the system needs
  from the message (design-for-replay, "Relying on another system", second case;
  this section has no id).
- Losses accepted by the owner (t88): (a) a purge of Northwind's queue, which
  only Northwind or we could do, and we won't; (b) the owner believes their
  queue keeps messages until acknowledged, with no TTL, length limit or
  dead-lettering, to be confirmed with Northwind in slice 0 (t110); (c) nothing
  is lost on replay, since the event keeps everything used.
- A message is recorded once per Northwind message id, which Northwind never
  reuses (t89), held by a unique key on the events table (t117).
- A redelivered message whose change is already stored stores nothing new (t54;
  design-for-replay#outside-effect-once-per-event).
- The projector makes a change current only if its vendor change time is later,
  in one conditional statement (t55, the session's pick: order-free, safe across
  pods). Equal change times: the later sent time wins, then the later arrival
  (t90).
- The service's replicas consume the queue side by side (t56, the session's
  pick: no single consumer to stop).

### Weekly catalogue baseline
- Each weekly upload records its rows as changes dated at the catalogue's issue
  date, so later feed changes win (t93).
- A row's change time is the start of the issue date in Stockholm; its sent
  time is empty; it is marked as from the weekly catalogue (t135).
- Only rows whose price or stock differ from the part's current ones are
  recorded (t136).
- Uploading the same issue date again stores nothing new (t124;
  design-for-replay#outside-effect-once-per-event).
- The existing v1 part call keeps returning the weekly catalogue price as today
  (t94, t125).

### Checks on entry and failures
- A message's checks report every violation in it at once (t61;
  scrub-on-entry#validate-at-boundary); fields not acted on are dropped (t62;
  scrub-on-entry#discard-unused-fields).
- A unit price of 0.00 or below is invalid (t145); a sent time earlier than the
  change time is accepted as it is (t146).
- A message that fails its checks has its own failure identity (t58;
  failure-identity#give-failure-identity) and is stored as a "Northwind change
  rejected" event with its reasons and body, then acknowledged; staff can see
  it; nothing is dropped silently (t91, t118, t145).
- A database or broker failure gets no identity and leaves the message
  unacknowledged for redelivery (t59; failure-identity#give-failure-identity).
- AMQP errors are turned into the `northwind` package's own failures there
  (t60; failure-identity#translate-at-entry).
- A change for a part not in our catalogue is recorded and shown to staff (t92,
  t120); the endpoint answers 404 for a part not in our catalogue (t121).

### Public API
- Charged price and availability are served by a new v1 endpoint (t63;
  grow-dont-break#apply-additive-directly), `GET /v1/parts/{part_number}/offer`
  (t64, the session's pick: v1 conventions unseen; follow v1's existing style
  if it differs).
- Price: a decimal string with two places (t65, the session's pick: no float
  rounding in clients), in SEK (t98, t114), with our currency's code beside it
  (t67, the session's pick).
- Availability: `in_stock` or `out_of_stock` (t25, t66); a catalogue part with
  nothing recorded gets a null price and `unknown` availability (t137, t138).
- No rate held for Northwind's currency on or before the day: null price (t147).
- Recorded responses for every existing v1 call are built in "Quote customers
  the price we charge for a Northwind part", the first story to touch the v1
  router (t144).
- In normal running a change reaches the endpoint within five minutes of
  Northwind's sent time (t69; the prompt: "a customer never sees a price more
  than five minutes behind what the vendor sent").

### Pricing
- Charged price = vendor price × 1.18 × the day's rate, computed exactly and
  rounded once to whole cents, half away from zero (t95).
- The 18% margin is a named constant in `pricing` (t126, the session's pick: t5
  rules out changing it).
- The rate is the one finance loads that morning for the Stockholm day the
  customer asks (t96, t112); if that day's rate is not held, the latest earlier
  rate (t97).
- The staff page's charged price uses the same day's rate (t127).

### Clock and zone
- Every instant is UTC from the moment it is parsed (t57;
  utc-computation#convert-to-utc-on-entry).
- "Today" and the rate's day are the working day of the Stockholm office,
  computed in Europe/Stockholm (t99, t111; utc-computation#utc-unless-one-zone-matters).
  Why: staff work by that office's day, and finance loads the rate that morning.
- Northwind's own offset is not kept; staff see times in Stockholm time (t100,
  t116; utc-computation#keep-offset-people-read, owner's answer).
- Lag is, for the latest message received, our receive time minus Northwind's
  sent time (t101); behind means more than five minutes (t4); stopped means no
  message for 5 minutes (t102, t133), and before the first message ever the
  feed is shown as stopped (t149).

### Signals
- The service emits the feed's lag and time since its last message as metrics
  (t73; dont-fly-blind#no-failure-signals), and the count of rejected messages
  (t119; dont-fly-blind#no-failure-signals).
- No count of processed messages stands in for those (t74;
  dont-fly-blind#vanity-metrics).

### Changes, flags and rollback
- No code-level flag guards the new endpoint or the new staff pages (t70;
  flag-your-changes#decide-what-needs-flag).
- The two horizontal slices run behind `northwind_feed_consuming`, off by
  default (t80; flag-your-changes#wire-behind-flag-off), a rollout flag turned on
  in staging, against Northwind's test queue, then production (t81;
  flag-your-changes#activate-progressively), removed in its own story once the
  charged price is live (t82; flag-your-changes#remove-rollout-flags).
- Each story ships and rolls back as its own deploy (t71;
  many-more-much-smaller-steps#shared-rollback-fate); no story mixes
  reorganising code with new behaviour (t72;
  many-more-much-smaller-steps#mixed-structural-behavioral).
- Each story adds its own database migration, numbered when it merges (t143,
  the session's pick: parallel stories never collide).
- This file is the feature's design document (t76;
  say-it-once#feature-reasoning-in-design-doc).

### Slices
- Slice 0: yes, because the codebase has never run AMQP (t77;
  thin-vertical-slice#needs-slice-zero), run against Northwind's test queue
  (t105).
- Cut by part (t134; thin-vertical-slice#one-slice-not-split), most wanted first
  (t2: price, then availability): charged price, weekly catalogue baseline,
  availability, feed status with rejected messages.
- The charged-price part is cut by layer, behind the flag (t79;
  thin-vertical-slice#one-slice-not-split): 1a recording changes (horizontal),
  1b current state per part (horizontal), 1c the charged-price endpoint
  (vertical, shows use).
- Size reason: about 900 changed lines uncut, against about 250 for code that
  handles money and concurrency.
- Marks: Slice 0; 1a horizontal; 1b horizontal; 1c vertical; 2, 3, 4 vertical.

## Stories

### Receive Northwind's messages in our cluster

Slice 0. For the people who run the service: the new AMQP path works end to
end, doing no business work.

Acceptance:
- Running in our Kubernetes cluster, the service connects to Northwind's test
  queue and logs the message id and part number of a message sent there.
- That message is still on Northwind's test queue afterwards: it is not
  acknowledged.
- This file records Northwind's confirmation that its test and production
  queues keep every message until it is acknowledged, with no time-to-live,
  length limit or dead-lettering.

Black-box: none.

### Keep every change Northwind sends, once

Slice 1a, horizontal, behind `northwind_feed_consuming`.

As a customer of ours, I need every change Northwind sends kept exactly once,
so that my price is built from all of them.

Acceptance:

```gherkin
Scenario: a change Northwind sends is recorded
  Given northwind_feed_consuming is on
  When Northwind sends message M1 for part "NW-1001" with unit price 10.00, quantity on hand 7, changed at 2020-01-15T10:00:00Z, sent at 2020-01-15T10:00:05Z
  Then one change is recorded for M1 with NW-1001, 10.00, 7, 2020-01-15T10:00:00Z and 2020-01-15T10:00:05Z
  And M1 is acknowledged

Scenario: a redelivered message is recorded once
  Given northwind_feed_consuming is on
  And change M1 is recorded
  When Northwind delivers M1 again
  Then one change is recorded for M1
  And M1 is acknowledged

Scenario: a stop during delivery loses nothing
  Given northwind_feed_consuming is on
  And Northwind is delivering M1
  When the service is stopped before acknowledging M1 and started again
  Then one change is recorded for M1
  And M1 is acknowledged

Scenario: a message sent before its change time is recorded as it is
  Given northwind_feed_consuming is on
  When Northwind sends M4 for "NW-1001" changed at 2020-01-15T10:00:05Z, sent at 2020-01-15T10:00:00Z
  Then one change is recorded for M4

Scenario Outline: a message that fails its checks is kept aside, not dropped
  Given northwind_feed_consuming is on
  When Northwind sends message M2 with <field> <value>
  Then a rejection is recorded for M2 naming <field>
  And the rejection holds M2's message body
  And no change is recorded for M2
  And M2 is acknowledged

  Examples:
    | field            | value       |
    | part number      | ""          |
    | unit price       | -1.00       |
    | unit price       | 0.00        |
    | quantity on hand | -3          |
    | changed at       | "yesterday" |
    | sent at          | missing     |
    | message body     | "not json"  |

Scenario: every violation in one message is named
  Given northwind_feed_consuming is on
  When Northwind sends M3 with unit price -1.00 and quantity on hand -3
  Then one rejection is recorded for M3 naming unit price
  And that rejection names quantity on hand

Scenario: nothing is read while the flag is off
  Given northwind_feed_consuming is off
  When Northwind sends M1
  Then no change is recorded for M1
  And M1 is still on Northwind's queue
```

- A change for a part not in our catalogue is recorded like any other.

Black-box: none.

Constraints:
- A unique key on the Northwind message id makes a second insert of the same
  message fail, so two replicas receiving it both acknowledge it and only one
  stores it.
- No message is acknowledged before its change or rejection is stored.

Depends on: Receive Northwind's messages in our cluster.

### Show the change with the latest vendor change time as current

Slice 1b, horizontal, behind `northwind_feed_consuming`.

As a customer of ours, I need a part's current price to come from Northwind's
latest change, so that a late message cannot bring back an old price.

Acceptance:

```gherkin
Scenario: a newer change becomes current
  Given Northwind sent C1 for "NW-1001": 10.00, quantity 7, changed 2020-01-15T10:00:00Z
  When Northwind sends C2 for NW-1001: 12.00, quantity 0, changed 2020-01-16T09:00:00Z
  Then NW-1001's current Northwind price is 12.00
  And NW-1001's current quantity on hand is 0

Scenario: a late older change does not replace the current one
  Given Northwind sent C2 for "NW-1001": 12.00, quantity 0, changed 2020-01-16T09:00:00Z
  When Northwind sends C1 for NW-1001: 10.00, quantity 7, changed 2020-01-15T10:00:00Z
  Then NW-1001's current Northwind price is 12.00
  And NW-1001's current quantity on hand is 0

Scenario Outline: equal change times are decided by sent time, then by arrival
  Given Northwind sent C3 for "NW-1001": 11.00, quantity 5, changed 2020-01-17T08:00:00Z, sent 2020-01-17T08:00:05Z
  When Northwind sends C4 for NW-1001: 13.00, quantity 4, changed 2020-01-17T08:00:00Z, sent <C4 sent>
  Then NW-1001's current Northwind price is <price>

  Examples:
    | C4 sent              | price |
    | 2020-01-17T08:00:10Z | 13.00 |
    | 2020-01-17T08:00:01Z | 11.00 |
    | 2020-01-17T08:00:05Z | 13.00 |
```

Black-box: none.

Constraints:
- Only the projector writes current state, and it makes a change current only
  when that change is later, in one conditional statement, so replicas applying
  changes at once still end on the latest.
- Rebuilding current state from the recorded changes gives the same state.

Depends on: Keep every change Northwind sends, once.

### Quote customers the price we charge for a Northwind part

Slice 1c, vertical, the walking skeleton.

As a customer of ours, I need the charged price of a Northwind part, so that
the price I'm quoted is current.

Acceptance:

```gherkin
Scenario: a customer sees the charged price of a change Northwind sent
  Given part "NW-1001" in our catalogue
  And the only rate held for Northwind's currency is 2.0000 SEK, dated 2020-01-15
  When Northwind sends C for NW-1001: 10.00, quantity 7, changed 2020-01-15T10:00:00Z, sent 2020-01-15T10:00:05Z
  Then the offer for NW-1001 has price "23.60"
  And the offer for NW-1001 has currency "SEK"

Scenario: a catalogue part with nothing recorded has no price yet
  Given part "NW-1001" in our catalogue
  When a customer asks for the offer for NW-1001
  Then the response is 200
  And the offer's price is null

Scenario: a part not in our catalogue is not found
  When a customer asks for the offer for "NW-9999"
  Then the response is 404

Scenario: with no rate ever held there is no price
  Given part "NW-1001" in our catalogue
  And no rate is held for Northwind's currency
  And Northwind sent a change for NW-1001 with unit price 10.00
  When a customer asks for the offer for NW-1001
  Then the offer's price is null

Scenario Outline: the charged price is the vendor price plus 18%, converted, rounded once
  Given NW-1001's current Northwind price is <vendor price>
  And the rate for today is <rate>
  When a customer asks for the offer for NW-1001
  Then the offer's price is "<charged>"

  Examples:
    | vendor price | rate   | charged |
    | 10.00        | 2.0000 | 23.60   |
    | 1.00         | 1.0000 | 1.18    |
    | 0.01         | 1.0000 | 0.01    |
    | 0.05         | 1.0000 | 0.06    |
    | 3.75         | 1.0000 | 4.43    |

Scenario Outline: the rate is the one for the Stockholm day the customer asks
  Given a rate of 1.5000 SEK dated 2026-03-01
  And a rate of 2.0000 SEK dated 2026-03-02
  And NW-1001's current Northwind price is 10.00
  When a customer asks for the offer for NW-1001 at <now>
  Then the offer's price is <price>

  Examples:
    | now                       | price   |
    | 2026-03-01T22:30:00Z      | "17.70" |
    | 2026-03-01T23:30:00Z      | "23.60" |
    | 2026-03-02T02:30:00+03:00 | "23.60" |
    | 2026-03-03T09:00:00Z      | "23.60" |
    | 2026-02-28T12:00:00Z      | null    |
```

- Every existing v1 call returns the response recorded for it before this
  story.

Black-box: the epic's public API pair.

Constraints:
- In normal running, a change reaches the offer within five minutes of
  Northwind's sent time.

Notes:
- `northwind_feed_consuming` must be on in production when this ships.

Depends on: Show the change with the latest vendor change time as current.

### Price a part from the weekly catalogue until Northwind's feed changes it

Slice 2, vertical.

As a customer of ours, I need a price for a part the feed has not changed yet,
so that every catalogue part has a current price.

Acceptance:

```gherkin
Scenario: an uploaded catalogue prices a part with nothing recorded
  Given part "NW-1001" in our catalogue
  And the only rate held for Northwind's currency is 2.0000 SEK, dated 2020-01-01
  When a staff member uploads Northwind's catalogue issued 2020-01-13 listing NW-1001 at 10.00 with quantity 7
  Then the offer for NW-1001 has price "23.60"
  And a weekly-catalogue change is recorded for NW-1001, changed at 2020-01-12T23:00:00Z, with no sent time

Scenario: an older catalogue does not replace a newer feed price
  Given part "NW-1001" in our catalogue
  And the only rate held for Northwind's currency is 2.0000 SEK, dated 2020-01-01
  And Northwind sent a change for NW-1001: 12.00, quantity 0, changed 2020-01-14T09:00:00Z
  When a staff member uploads the catalogue issued 2020-01-13 listing NW-1001 at 10.00 with quantity 7
  Then the offer for NW-1001 has price "28.32"

Scenario: a newer catalogue replaces an older feed price
  Given part "NW-1001" in our catalogue
  And the only rate held for Northwind's currency is 2.0000 SEK, dated 2020-01-01
  And Northwind sent a change for NW-1001: 12.00, quantity 0, changed 2020-01-10T09:00:00Z
  When a staff member uploads the catalogue issued 2020-01-13 listing NW-1001 at 10.00 with quantity 7
  Then the offer for NW-1001 has price "23.60"

Scenario: an unchanged row is not recorded
  Given Northwind sent a change for "NW-1001": 10.00, quantity 7, changed 2020-01-10T09:00:00Z
  When a staff member uploads the catalogue issued 2020-01-13 listing NW-1001 at 10.00 with quantity 7
  Then no weekly-catalogue change is recorded for NW-1001

Scenario: uploading the same catalogue again records nothing new
  Given the catalogue issued 2020-01-13 listing "NW-1001" at 10.00 with quantity 7 was uploaded
  And Northwind then sent a change for NW-1001: 12.00, quantity 0, changed 2020-01-14T09:00:00Z
  When a staff member uploads the catalogue issued 2020-01-13 again
  Then one weekly-catalogue change is recorded for NW-1001
```

- Every existing v1 call returns the response recorded for it before this
  story, the weekly catalogue price included.

Black-box: the catalogue upload pair, the first two scenarios.

Notes:
- The entry point is the existing catalogue upload page in the staff tool
  (t148).

Depends on: Quote customers the price we charge for a Northwind part.

### Tell a customer whether a part is in stock

Slice 3, vertical.

As a customer of ours, I need a part's availability, so that I can decide
whether to order now or wait.

Acceptance:

```gherkin
Scenario Outline: availability follows the current quantity on hand
  Given part "NW-1001" in our catalogue
  And Northwind sent a change for NW-1001 with quantity on hand <quantity>
  When a customer asks for the offer for NW-1001
  Then the offer's availability is <availability>

  Examples:
    | quantity | availability |
    | 7        | in_stock     |
    | 1        | in_stock     |
    | 0        | out_of_stock |

Scenario: a part with nothing recorded has unknown availability
  Given part "NW-1001" in our catalogue
  When a customer asks for the offer for NW-1001
  Then the offer's availability is unknown
```

Black-box: none.

Depends on: Quote customers the price we charge for a Northwind part.

### Tell staff when the feed falls behind, stops or rejects a message

Slice 4, vertical.

As a staff member, I need to see the feed's health, so that I can act when
customers' prices go stale.

Acceptance:

```gherkin
Scenario Outline: the feed is behind when its latest message took more than five minutes
  Given the latest message was sent at 2026-03-02T10:00:00Z
  And it was received at <received>
  When a staff member opens the feed status
  Then the feed is shown as <lag>

  Examples:
    | received             | lag                              |
    | 2026-03-02T10:04:59Z | current                          |
    | 2026-03-02T10:05:00Z | current                          |
    | 2026-03-02T10:05:01Z | behind by more than five minutes |

Scenario Outline: the feed has stopped after five minutes with no message
  Given the latest message was received at 2026-03-02T10:00:00Z
  When a staff member opens the feed status at <now>
  Then the feed is shown as <flow>

  Examples:
    | now                  | flow    |
    | 2026-03-02T10:04:59Z | running |
    | 2026-03-02T10:05:00Z | stopped |

Scenario: a feed that has never sent a message is stopped
  Given no message has ever been received
  When a staff member opens the feed status
  Then the feed is shown as stopped

Scenario: staff see a rejected message with its reasons
  Given a rejection is recorded for M2 naming unit price
  When a staff member opens the feed status
  Then the rejected messages list M2 with its reasons and its message body
  And the rejected count is 1
```

- The service emits the feed's lag, the time since its last message, and the
  count of rejected messages as metrics.

Black-box: the epic's feed status pair.

Depends on: Keep every change Northwind sends, once.

### Remove the northwind_feed_consuming flag

Structural. Removes the flag and its off path once "Quote customers the price
we charge for a Northwind part" is live in production; no behavioural story
needs it, flag-your-changes#remove-rollout-flags asks for it.

Acceptance:
- No code reads `northwind_feed_consuming`.
- Every remaining test passes unchanged.

Depends on: Quote customers the price we charge for a Northwind part.

---

# Epic B: Staff part history

As a staff member, I need a part's price and stock history, so that I can
answer why a price or stock level is what it is. (t3)

Out of scope:
- Staff editing prices or stock.
- Customers seeing a part's history.
- Any change to how the feed is received.

## Verification

- Entry point: the staff tool's part page and search page, server-rendered,
  driven in Go over HTTP (t34). Changes enter through the local RabbitMQ
  container standing in for Northwind's queue (t35); Postgres runs for real
  (t11).
- Observed: the page content.
- Unit tests: Go, `go test` (t10); search days, time display and "previous
  change" rules are proven in unit tests (t20).
- Unhappy pick: a late older change does not replace the current one, a wrong
  result ranked above degraded experience (t16;
  testing__black-box-integration#one-happy-one-unhappy).
- What the actor does next: with a history entry, staff quote its price and
  both times in their reply (t30); with a search result, they open its page
  (t31).
- Access: the staff tool's existing sign-in and roles cover the new pages; every
  staff member sees them (t104).

Black-box pair (approved at t32, with the charged-price line from t26):

```gherkin
Scenario: staff see a part's change with both vendor times
  Given part "NW-1001" in our catalogue
  And the only rate held for Northwind's currency is 2.0000 SEK, dated 2020-01-01
  And Northwind sent C1 for NW-1001: 10.00, quantity 7, changed 2020-01-15T10:00:00Z, sent 2020-01-15T10:00:05Z
  When a staff member opens NW-1001
  Then the current Northwind unit price is 10.00
  And the charged price is 23.60 SEK
  And the quantity on hand is 7
  And the history holds C1 changed "2020-01-15 11:00:00", sent "2020-01-15 11:00:05"

Scenario: a late older change does not replace the current one
  Given Northwind sent C2 for "NW-1001": 12.00, quantity 0, changed 2020-01-16T09:00:00Z, sent 2020-01-16T09:00:03Z
  And Northwind then sent C1 for NW-1001: 10.00, quantity 7, changed 2020-01-15T10:00:00Z, sent 2020-01-16T09:05:00Z
  When a staff member opens NW-1001
  Then the current Northwind unit price is 12.00
  And the quantity on hand is 0
  And the history lists C2 then C1
```

## Architecture

Epic B shares Epic A's architecture; these decisions are its own:
- Staff see both Northwind's unit price and our charged price (t26).
- A part's history lists the newest vendor change time first (t68, the
  session's pick: matches "latest change wins").
- Times are shown as `YYYY-MM-DD HH:MM:SS` in Stockholm time (t139, the
  session's pick: plain and sortable; t116).
- A charged price is shown for any part with a recorded change, catalogue or not
  (t152, the session's pick: explains every price shown).
- Search filters (t103): part number prefix; current stock status; went out of
  stock within a date range, today by default; price changed within a date
  range.
- "Went out of stock" on a day: a change whose vendor change time falls on that
  Stockholm day, with quantity 0, where the part's previous change by vendor
  change time had more than 0 (t150).
- "Price changed" on a day: a change whose vendor change time falls on that
  Stockholm day with a price different from the previous change's (t151).
- Filters combine with AND (t140, the session's pick); results are listed by
  part number ascending (t141, the session's pick), 50 per page (t142, the
  session's pick).
- Slices: cut by part, part page first, then search (t83;
  thin-vertical-slice#one-slice-not-split); both vertical; no slice 0, as the
  staff tool and the feed are already wired by then
  (thin-vertical-slice#needs-slice-zero).

## Stories

### See a part's current price and stock with every change behind it

Slice 1, the walking skeleton.

As a staff member, I need a part's current prices, stock and history, so that
I can answer why its price is what it is.

Acceptance:

```gherkin
Scenario: staff see a part's change with both vendor times
  Given part "NW-1001" in our catalogue
  And the only rate held for Northwind's currency is 2.0000 SEK, dated 2020-01-01
  And Northwind sent C1 for NW-1001: 10.00, quantity 7, changed 2020-01-15T10:00:00Z, sent 2020-01-15T10:00:05Z
  When a staff member opens NW-1001
  Then the current Northwind unit price is 10.00
  And the charged price is 23.60 SEK
  And the quantity on hand is 7
  And the history holds C1 changed "2020-01-15 11:00:00", sent "2020-01-15 11:00:05"

Scenario: a late older change does not replace the current one
  Given Northwind sent C2 for "NW-1001": 12.00, quantity 0, changed 2020-01-16T09:00:00Z, sent 2020-01-16T09:00:03Z
  And Northwind then sent C1 for NW-1001: 10.00, quantity 7, changed 2020-01-15T10:00:00Z, sent 2020-01-16T09:05:00Z
  When a staff member opens NW-1001
  Then the current Northwind unit price is 12.00
  And the quantity on hand is 0
  And the history lists C2 then C1

Scenario: a catalogue entry is marked as from the weekly catalogue
  Given the catalogue issued 2020-01-13 listing "NW-1001" at 10.00 with quantity 7 was uploaded
  When a staff member opens NW-1001
  Then the history holds an entry from the weekly catalogue changed "2020-01-13 00:00:00" with no sent time

Scenario: a part outside our catalogue is shown and marked
  Given Northwind sent C9 for "NW-9999": 10.00, quantity 2
  When a staff member opens NW-9999
  Then the current Northwind unit price is 10.00
  And the page says NW-9999 is not in our catalogue

Scenario Outline: times are shown on the Stockholm clock
  Given Northwind sent a change for "NW-1001" changed at <changed at>
  When a staff member opens NW-1001
  Then the history shows it changed "<shown>"

  Examples:
    | changed at                | shown               |
    | 2020-01-15T23:30:00Z      | 2020-01-16 00:30:00 |
    | 2020-07-15T22:30:00Z      | 2020-07-16 00:30:00 |
    | 2020-07-16T00:30:00+03:00 | 2020-07-15 23:30:00 |
```

- A catalogue part with nothing recorded shows that no change has been
  recorded.

Black-box: the epic's pair, the first two scenarios.

Depends on: Quote customers the price we charge for a Northwind part; Price a
part from the weekly catalogue until Northwind's feed changes it.

### Find parts that ran out of stock or changed price on a day

Slice 2, vertical.

As a staff member, I need to find parts by stock and price changes, so that I
can answer questions about many parts at once.

Acceptance:

```gherkin
Scenario Outline: a part went out of stock on a day when its quantity dropped to 0
  Given part "NW-1001" had quantity <previous> from a change at 2026-03-01T08:00:00Z
  And Northwind sent a change for NW-1001 with quantity <new>, changed at 2026-03-02T09:00:00Z
  When a staff member searches for parts that went out of stock on 2026-03-02
  Then NW-1001 is <listed>

  Examples:
    | previous  | new | listed     |
    | 4         | 0   | listed     |
    | 0         | 0   | not listed |
    | no change | 0   | not listed |

Scenario: a part restocked later the same day is still listed
  Given part "NW-1001" had quantity 4 from a change at 2026-03-01T08:00:00Z
  And Northwind sent a change for NW-1001 with quantity 0, changed at 2026-03-02T09:00:00Z
  And Northwind sent a change for NW-1001 with quantity 5, changed at 2026-03-02T15:00:00Z
  When a staff member searches for parts that went out of stock on 2026-03-02
  Then NW-1001 is listed

Scenario: the previous change is the earlier vendor change, whatever arrived first
  Given Northwind sent a change for "NW-1001" with quantity 0, changed at 2026-03-02T09:00:00Z
  And Northwind then sent a change for NW-1001 with quantity 4, changed at 2026-03-01T08:00:00Z
  When a staff member searches for parts that went out of stock on 2026-03-02
  Then NW-1001 is listed

Scenario Outline: the day is the Stockholm working day
  Given part "NW-1001" had quantity 4 from a change at 2026-03-01T08:00:00Z
  And Northwind sent a change for NW-1001 with quantity 0, changed at <changed at>
  When a staff member searches for parts that went out of stock on 2026-03-02
  Then NW-1001 is <listed>

  Examples:
    | changed at           | listed     |
    | 2026-03-01T22:30:00Z | not listed |
    | 2026-03-01T23:30:00Z | listed     |
    | 2026-03-02T22:59:59Z | listed     |
    | 2026-03-02T23:00:00Z | not listed |

Scenario Outline: a part's price changed on a day when it differs from the previous change
  Given part "NW-1001" had price 10.00 from a change at 2026-03-01T08:00:00Z
  And Northwind sent a change for NW-1001 with price <price>, changed at 2026-03-02T09:00:00Z
  When a staff member searches for parts whose price changed on 2026-03-02
  Then NW-1001 is <listed>

  Examples:
    | price | listed     |
    | 12.00 | listed     |
    | 10.00 | not listed |

Scenario: filters combine
  Given part "NW-1001" is out of stock
  And part "NW-2002" is out of stock
  And part "NW-1002" is in stock
  When a staff member searches for part numbers starting "NW-10" that are out of stock
  Then the results list NW-1001 only
```

- With no date chosen, the date filters use today's Stockholm date.
- Each result shows the part number, the current Northwind price and the
  quantity on hand, and links to the part's page.
- Results are listed by part number, 50 per page.

Black-box: none.

Depends on: See a part's current price and stock with every change behind it.

---

# Dependency summary

1. Receive Northwind's messages in our cluster
   → Keep every change Northwind sends, once
   → Show the change with the latest vendor change time as current
   → Quote customers the price we charge for a Northwind part.
2. Tell staff when the feed falls behind, stops or rejects a message can run in
   parallel with the last two of those once "Keep every change Northwind sends,
   once" lands.
3. After "Quote customers the price we charge for a Northwind part": "Price a
   part from the weekly catalogue until Northwind's feed changes it", "Tell a
   customer whether a part is in stock" and "Remove the northwind_feed_consuming
   flag" can run in parallel; each numbers its migration when it merges (t143).
4. See a part's current price and stock with every change behind it needs the
   charged-price story and the weekly-catalogue story;
   Find parts that ran out of stock or changed price on a day needs it.
