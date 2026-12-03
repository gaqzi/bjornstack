# Session P01

The first prompt is the p2-vendor-stream spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find the Go service: the working directory doesn't appear to contain its code, and I can only read files by path. I'll ask where it is (t1) so I can read the v1 router, the staff tool, the exchange-rate table and the parts schema myself instead of asking you about them.

This first step pins down the goal. Your request has two groups of people in it: customers (stale prices, items 4–6) and staff (history, search, feed health, items 2, 3 and 8). I need to know whether that's one feature or two.

**t1.** Where is the service's code? Please give an absolute path, or add it as a working directory, so I can read it before asking anything it can answer.

**t2.** Here's my draft of the goal sentence:

> As a customer of ours, I need the charged price and availability of a Northwind part to follow Northwind's feed, so that the price I'm quoted is current.

Options: (a) keep it as written; (b) the real reason customers want this is something else, such as being able to trust availability before ordering. Tell me which reason it is. I'd pick (a), because your request names stale prices as today's problem. Which is it?

**t3.** Why do staff want a part's change history with both vendor timestamps, plus search such as "went out of stock today"? I need one reason. Options:
- (a) to answer a customer's or a colleague's question about why a price or stock level is what it is;
- (b) to act on stock changes, such as chasing parts that ran out;
- (c) something else.

Staff would want this even if customers never saw the feed, so I'd file it as a second epic in this session, with its own sentence and stories. Which reason is it?

**t4.** Why do staff want to see the feed's lag and whether it has stopped? Options:
- (a) to know when customers are seeing prices older than five minutes, so they can act. That makes it a check on the customer feature.
- (b) part of the staff epic in t3.
- (c) something else.

I'd pick (a). Which is it?

**t5.** These are my proposed out-of-scope lines. Strike or reword any of them:
- Orders, purchasing, and any change to how customers log in (from your request).
- Feeds from suppliers other than Northwind.
- Changing the 18% margin, or how the daily exchange rate is obtained.
- Staff editing prices or stock by hand in the staff tool.

**t6.** Exit test, in your own words and in one sentence: what is true after this ships that isn't true today?

## Turn 1 (owner)

**t1:** I can't give you the code in this session. Work from the request and my answers, and ask me anything you'd otherwise read from the code.

**t2:** (a). Price is what customers care about most, and availability comes second.

**t3:** (a). Staff need to answer a customer's or a colleague's question about why a price or stock level is what it is. Filing it as a second epic is fine.

**t4:** (a). It's a check on the customer feature, so staff can act when prices fall more than five minutes behind or the feed stops.

**t5:** Keep all four lines as written.

**t6:** Customers see Northwind's current price and availability within minutes instead of a weekly snapshot, and no change from the feed is ever lost or counted twice.

## Turn 2 (session)

The goal is settled (t2, t3, t4, t6), and this work builds code, so the architecture phase runs after this one. This step decides how we'll know each part works: what each test drives, what it observes, and what is stubbed. That covers two epics:
- **A, customer price feed:** t2's sentence. Its checks are items 1 and 4–8.
- **B, staff part history:** t3's reason. Its sentence is "As a staff member, I need a part's price and stock history, so that I can answer why a price or stock level is what it is."

I have no code to read, so the drafts below name no API paths. Those are settled in the architecture phase.

**Calls**

t7 (call): The feature is filed as two epics in one file, customer price feed and staff part history, because t3.
t8 (call): Epic A has two boundaries: the public API, fed through the vendor queue, and a feed-status page in the staff tool. The reason is t4.
t9 (call): The end-to-end tests that drive the public API and the feed are written in Go, because "a Go service on Postgres".
t10 (call): Unit tests are written in Go and run with `go test`, because "a Go service on Postgres".
t11 (call): Postgres and the service's own feed consumer run for real in black-box tests, because testing__black-box-integration#real-inside-stub-outside.
t12 (call): The vendor's hosted queue is replaced by a local stand-in that redelivers any message not acknowledged, because testing__black-box-integration#real-inside-stub-outside.
t13 (call): Consumer contract tests cover only the message fields and the acknowledge/redeliver behaviour we use, because testing__contract#identify-what-you-use.
t14 (call): Epic A's API unhappy path is a change surviving a restart in the middle of delivery, because testing__black-box-integration#one-happy-one-unhappy ranks data loss first; not a late change overwriting: that's a wrong result, ranked second.
t15 (call): The feed-status unhappy path is a feed that is behind being shown as behind, because testing__black-box-integration#one-happy-one-unhappy ranks a wrong result above a degraded experience.
t16 (call): Epic B's unhappy path is a late, older change not replacing the current one, because testing__black-box-integration#one-happy-one-unhappy ranks a wrong result above a degraded experience.
t17 (call): Decisions that depend on time (lag, stopped, "today", which day's rate) are unit-tested with "now" passed in, because time-in-tests#how-tests-get-times.
t18 (call): Black-box tests use vendor times from 2020, or the moment the test runs, because time-in-tests#fixed-times-far-from-boundaries.
t19 (call): The code reads the clock once per message or request, because time-in-tests#clock-in-coordination-only.
t20 (call): Each rule's cases, such as price rounding, are proven in unit tests rather than through the entry point, because testing#push-tests-down.

**Draft pairs** (each `When` is one action; the vendor's figures carry no currency, because you named none)

```gherkin
# Epic A, public API
Scenario: a customer sees the charged price of a change Northwind sent
  Given part "NW-1001" in our catalogue
  And the daily rate held for Northwind's currency is 2.0000
  When Northwind sends change C for NW-1001 with unit price 10.00, quantity on hand 7, changed at 2020-01-15T10:00:00Z, sent at 2020-01-15T10:00:05Z
  Then the public API's price for NW-1001 is 23.60

Scenario: a change delivered while the service restarts is kept once
  Given part "NW-1001" in our catalogue
  And the daily rate held for Northwind's currency is 2.0000
  And Northwind is delivering change C as above
  When the service is stopped before acknowledging C and started again
  Then the public API's price for NW-1001 is 23.60
  And change C is recorded once

# Epic A, staff feed status
Scenario: a current feed is shown as current
  Given Northwind sent a change sent at the moment the test runs
  When a staff member opens the feed status
  Then the feed is shown as current

Scenario: a feed behind by more than five minutes is shown as behind
  Given Northwind sent a change sent at 2020-01-15T10:00:05Z
  When a staff member opens the feed status
  Then the feed is shown as behind by more than five minutes

# Epic B, staff part page
Scenario: staff see a part's change with both vendor times
  Given Northwind sent change C1 for NW-1001: 10.00, quantity 7, changed 2020-01-15T10:00:00Z, sent 2020-01-15T10:00:05Z
  When a staff member opens NW-1001
  Then the current vendor unit price is 10.00
  And the quantity on hand is 7
  And the history holds C1 with changed 2020-01-15T10:00:00Z and sent 2020-01-15T10:00:05Z

Scenario: a late older change does not replace the current one
  Given Northwind sent C2 for NW-1001: 12.00, quantity 0, changed 2020-01-16T09:00:00Z, sent 2020-01-16T09:00:03Z
  And Northwind then sent C1: 10.00, quantity 7, changed 2020-01-15T10:00:00Z, sent 2020-01-16T09:05:00Z
  When a staff member opens NW-1001
  Then the current vendor unit price is 12.00
  And the quantity on hand is 0
  And the history holds C1 and C2
```

**Questions**

**t21.** What kind of queue does Northwind host: SQS, AMQP or RabbitMQ, Google Pub/Sub, an HTTP pull API, or something else? I need this to pick the local stand-in, and to settle whether a test fake needs a shared compliance suite.

**t22.** Does Northwind publish a schema or spec for its messages? If so, the contract tests validate against it (testing__contract#validate-against-artifact).

**t23.** How do we prove existing v1 calls still work exactly as today? Options:
- (a) Record today's responses for every existing v1 call and run them as provider contracts against each change.
- (b) Customers already supply contract tests we can run.
- (c) Something else.

I'd pick (a). Which is it?

**t24.** What language should drive the staff-tool pages in end-to-end tests?
- **Go**, the main language: one toolchain.
- **TypeScript with Playwright Test**: auto-waiting, a trace viewer and its own runner keep a growing browser suite easier to debug.

I'd pick Go if the staff tool is server-rendered HTML. Is it, and which language do you choose?

**t25.** What availability does a customer see? Options:
- (a) In stock or out of stock.
- (b) The quantity on hand.
- (c) Bands, such as "low stock".

I'd pick (a), because quantity on hand is Northwind's figure. Which is it?

**t26.** On the part page, what "current price" do staff see? Options:
- (a) Northwind's unit price.
- (b) Our charged price.
- (c) Both.

I'd pick (c), because staff answer "why is the price what it is". Which is it?

**t27.** What does the customer do next with a part's charged price? My guess: compare it and decide whether to buy, with ordering itself out of scope.

**t28.** What does the customer do next with a part's availability? My guess: decide whether to order now or wait.

**t29.** What does the staff member do next with the feed status? My guess: raise a stopped or lagging feed with whoever runs the integration, or with Northwind.

**t30.** What does the staff member do next with a history entry? My guess: quote its price and both times in their reply to the customer or colleague.

**t31.** What does the staff member do next with a part in search results? My guess: open its page.

**t32.** Do you approve the six draft scenarios above as the pairs, possibly with changes? Once t25 and t26 are answered, I'll add the availability line to the first and the charged-price line to Epic B's.

## Turn 2 (owner)

t21: Northwind runs AMQP (RabbitMQ); their onboarding pack says so.

t22: Yes, they publish a JSON Schema for the change message in their integration docs.

t23: Customers don't supply contract tests, so (b) is out. How to prove it is your call; tell me what you pick and why.

t24: The staff tool is server-rendered HTML. The test language is your call; tell me what you pick and why.

t25: (a), in stock or out of stock. Customers care most about price, and stock comes second.

t26: (c), both.

t27: Yes, they compare it and decide whether to buy.

t28: Yes, they decide whether to order now or wait.

t29: Yes, they raise it with whoever runs the integration, or with Northwind if it's on their side.

t30: Yes, they quote the price and both times in their reply.

t31: Yes, they open its page.

t32: Approved as drafted, with the availability and charged-price lines added once t25 and t26 are in.

## Turn 3 (session)

The verification decisions are complete, so this is the architecture step. Below are the calls the rules settle, each numbered so you can correct it. After them come the questions that only you can answer. I won't draft any story until every question has an answer.

**Your phase-2 hand-backs, and calls that follow from your answers**

- t33 (call): Existing v1 calls are checked against today's recorded responses for every v1 call, run on each build, because of the session's pick, owner deferred: no customer contracts exist.
- t34 (call): Staff-tool end-to-end tests are written in Go over plain HTTP, reading the returned HTML, because of the session's pick, owner deferred: server-rendered pages need no browser.
- t35 (call): The black-box queue stand-in is a local RabbitMQ container, because of t21.
- t36 (call): There is no compliance suite, because of the compliance-test-suites index skip: one implementation, no stateful fake.
- t37 (call): Contract tests check our message expectations against Northwind's JSON Schema, because of testing__contract#validate-against-artifact.
- t38 (call): Each black-box test uses its own part numbers, because of testing__black-box-integration#scope-data-per-test.

**Architecture calls**

- t39 (call): One capability keeps Northwind's price and stock per part, its change history and the feed's health, because of domain-first-packaging#identify-domains.
- t40 (call): A second capability turns a vendor price into the price we charge, because of domain-first-packaging#identify-domains; not inside the first: its rules change for other reasons.
- t41 (call): The public API handler and staff pages call both capabilities, which never import each other, because of domain-first-packaging#no-sibling-domain-imports.
- t42 (call): The AMQP client sits in its own package that hands over the first capability's own change type, because of domain-first-packaging#wrap-external-at-boundary.
- t43 (call): That package is named `northwind`, because of the session's pick: names the system it talks to.
- t44 (call): Every decision about a message, a price or the feed's timing is a pure function that takes its data and "now" as arguments, because of compute-or-coordinate#logic-apart-from-collaborators.
- t45 (call): Each coordinator receives its collaborators already set up, because of testing__unit#collaborators-received-set-up.
- t46 (call): The first capability owns the recorded changes and each part's current Northwind price and stock, because of boundary-communication#single-owner.
- t47 (call): The staff pages and the API read that data only through the capability's exported functions, because of boundary-communication#explicit-contract.
- t48 (call): Exchange rates stay with the code that holds them today, because of boundary-communication#single-owner.
- t49 (call): The feed intake is written separately from the weekly catalogue load, because of earned-abstraction#keep-duplication-under-three.
- t50 (call): Each message is stored as a "Northwind change received" event in a Postgres table before anything acts on it, because of design-for-replay#act-only-after-stored.
- t51 (call): After the store, a projector writes the part's current price and stock, because of design-for-replay#act-only-after-stored.
- t52 (call): Only that projector writes current price and stock, because of design-for-replay#state-only-from-projectors.
- t53 (call): The stored event and the projector's write both come before the message is acknowledged, because of design-for-replay#act-only-after-stored.
- t54 (call): A redelivered message whose change is already stored stores nothing new, because of design-for-replay#outside-effect-once-per-event.
- t55 (call): The projector makes a change current only if its vendor change time is later than the current one's, in one conditional statement, because of the session's pick: order-free, safe across pods.
- t56 (call): The service's replicas consume the queue side by side, because of the session's pick: no single consumer to stop.
- t57 (call): Every instant becomes UTC where it is parsed, because of utc-computation#convert-to-utc-on-entry.
- t58 (call): A message that fails its checks has a failure identity of its own, because of failure-identity#give-failure-identity.
- t59 (call): A database or broker failure gets no identity and leaves the message unacknowledged, because of failure-identity#give-failure-identity.
- t60 (call): AMQP errors are turned into the `northwind` package's own failures at the point they enter, because of failure-identity#translate-at-entry.
- t61 (call): A message's checks report every violation in it at once, because of scrub-on-entry#validate-at-boundary.
- t62 (call): Message fields the code doesn't act on are dropped at entry, because of scrub-on-entry#discard-unused-fields.
- t63 (call): Charged price and availability are served by a new v1 endpoint, because of grow-dont-break#apply-additive-directly; not v2: nothing existing changes.
- t64 (call): The endpoint is `GET /v1/parts/{part_number}/offer`, because of the session's pick: v1 conventions unseen. Change it if v1 uses a different style.
- t65 (call): The charged price is sent as a decimal string with two places, because of the session's pick: no float rounding in clients.
- t66 (call): Availability is sent as `in_stock` or `out_of_stock`, because of t25.
- t67 (call): The response gives our currency's code beside the price, because of the session's pick: clients see the currency.
- t68 (call): A part's history lists the newest vendor change time first, because of the session's pick: matches the "latest wins" rule.
- t69 (call): In normal running, a change reaches the endpoint within five minutes of Northwind's sent time, because the prompt says "a customer never sees a price more than five minutes behind what the vendor sent".
- t70 (call): No code-level flag guards the new endpoint or the new staff pages, because of flag-your-changes#decide-what-needs-flag.
- t71 (call): Each story ships and rolls back as its own deploy, because of many-more-much-smaller-steps#shared-rollback-fate.
- t72 (call): No story mixes reorganising code with new behaviour, because of many-more-much-smaller-steps#mixed-structural-behavioral.
- t73 (call): The service emits the feed's lag and the time since its last message as metrics, because of dont-fly-blind#no-failure-signals.
- t74 (call): No count of processed messages stands in for those metrics, because of dont-fly-blind#vanity-metrics.
- t75 (call): Each capability exports only what the API handler and staff pages call, because of intentionally-public#promote-on-concrete-need.
- t76 (call): The design's reasoning is kept in the one markdown file this session writes, because of say-it-once#feature-reasoning-in-design-doc.
- t77 (call): There is a slice 0 that connects to Northwind's queue and logs one message, because of thin-vertical-slice#needs-slice-zero.
- t78 (call): Epic A is cut into charged price, then availability, then feed status, because of thin-vertical-slice#one-slice-not-split.
- t79 (call): The charged-price slice is cut by layer into 1a (recording changes), 1b (current state per part) and 1c (the charged-price endpoint), because of thin-vertical-slice#one-slice-not-split.
  - Size reason: about 900 changed lines uncut, against about 250 for code handling money and concurrency.
- t80 (call): Slices 1a and 1b run behind the flag `northwind_feed_consuming`, off by default, because of flag-your-changes#wire-behind-flag-off.
- t81 (call): The flag is a rollout flag, turned on in staging and then in production, because of flag-your-changes#activate-progressively.
- t82 (call): The flag and its off path are removed in their own story once 1c is live, because of flag-your-changes#remove-rollout-flags.
- t83 (call): Epic B is cut into the part page, then search, because of thin-vertical-slice#one-slice-not-split.

**Questions**

**t84.** What should the t39 capability (Northwind price and stock, history, feed health) be called? I recommend `supply`, citing domain-first-packaging#name-for-domain. Which do you pick?

| Name | What it stresses | Where it misleads |
|------|------------------|-------------------|
| `supply` | what our supplier offers per part | could suggest purchasing, which is out of scope |
| `partsupply` | supply state per part | long, and still sounds like purchasing |
| `supplierfeed` | the stream of changes | names the transport, not the record kept |
| `supplystate` | current state | hides the history |
| `sourcing` | where parts come from | sounds like choosing suppliers |

**t85.** What should the t40 capability (the price we charge) be called? I recommend `pricing`, citing domain-first-packaging#name-for-domain. Which do you pick?

| Name | What it stresses | Where it misleads |
|------|------------------|-------------------|
| `pricing` | working out prices | could seem to own vendor prices too |
| `charging` | what we charge | sounds like billing or payments |
| `markup` | the margin | hides the currency conversion |
| `saleprice` | the price we sell at | "sale" can read as a discount |
| `listprice` | the published price | may clash with the weekly catalogue's price |

**t86.** Which capability decides whether a part is in stock or out of stock? Options: (a) t39's; (b) t40's. I'd pick (a). Which is it?

**t87.** What marks a message as handled on Northwind's queue? Options:
- (a) An AMQP `basic.ack` per message, sent after its event is stored and projected.
- (b) One ack covering several messages once all of them are stored.

The feature changes nothing else on their side: it publishes nothing and declares nothing. I'd pick (a). Which is it?

**t88.** These are the ways a change could be lost. Please accept each one in your own words, or tell me what the design must do instead:
- (a) Someone deletes or purges messages from Northwind's queue before we read them.
- (b) Northwind's queue removes messages on its own through a time-to-live, a length limit or dead-lettering. Does their queue do any of this?
- (c) A replay needs a message again. Nothing is lost here, because each stored event keeps everything we use.

**t89.** Does each message carry an id that stays the same on redelivery, such as the AMQP `message-id` or a field in the schema? Options:
- (a) Yes: "recorded once" is keyed on that id.
- (b) No: part number plus vendor change time is the key.

I'd pick (a). Which is it?

**t90.** Two changes for one part have the same vendor change time. Which one is current? Options:
- (a) The one with the later sent time, then the later arrival.
- (b) The first one stored.

I'd pick (a). Which is it?

**t91.** What happens to a message that fails its checks, such as a missing part number or a negative price? Options:
- (a) Store a "change rejected" event holding the reasons and the message, acknowledge it, and count rejections on the feed-status page.
- (b) Never acknowledge it.
- (c) Send it to a dead-letter queue.

I'd pick (a). Which is it?

**t92.** What happens to a change for a part that isn't in our catalogue? Options:
- (a) Record it and show it to staff, but serve it to customers only once the part is in the catalogue.
- (b) Create the part.
- (c) Reject it as in t91.

I'd pick (a). Which is it?

**t93.** What price does a customer see before a part's first feed change? Options:
- (a) No price.
- (b) A one-time import at go-live records each catalogue price as a change.
- (c) Each weekly load also records its rows as changes dated at the catalogue's issue date, so later feed changes win.

I'd pick (c). Does the catalogue carry an issue date, and which option do you choose?

**t94.** Does any existing v1 call return Northwind price or stock today? If so, should it:
- (a) keep returning exactly what it returns today, or
- (b) keep the same shape, now fed by the feed?

I'd pick (a). Which is it?

**t95.** How is the charged price rounded? Options:
- (a) Apply margin and conversion exactly, then round once to whole cents, half away from zero.
- (b) The same, but round half to even.
- (c) Round after each step.

I'd pick (a). Which is it?

**t96.** Which day's rate applies? Options:
- (a) The rate for the day the customer asks.
- (b) The rate for the day of the vendor change.

I'd pick (a). Which is it?

**t97.** What happens when that day's rate isn't held yet? Options:
- (a) Use the latest rate held before that day.
- (b) Show no price.

I'd pick (a). Which is it?

**t98.** Where is the daily rate held (table or package), and how is it keyed? Is Northwind's currency fixed, or does each message carry it?

**t99.** Which zone's day do staff mean by "today", for example in "went out of stock today"?

**t100.** If Northwind's timestamps carry Northwind's own UTC offset, that offset is one a reader may care about (utc-computation#keep-offset-people-read). Should entries keep it beside the UTC time? Options:
- (a) Keep it, and show staff Northwind's clock time.
- (b) Drop it, and show staff times in the t99 zone.

I'd pick (b). Which is it?

**t101.** How is the feed's lag measured? Options:
- (a) For the latest message received, our receive time minus Northwind's sent time.
- (b) Now minus the sent time of the newest change.

I'd pick (a). Which is it?

**t102.** After how long without a message does the feed count as stopped? I'd pick 5 minutes, the same as the t4 threshold. What should it be?

**t103.** Which search filters do staff need? I'd pick these four:
- part number prefix;
- current stock status;
- "went out of stock" within a date range, defaulting to today;
- price changed within a date range.

Which do you want?

**t104.** Do the staff tool's existing sign-in and roles cover new pages as they are, with every staff member seeing them? I'd pick yes. Is that right?

**t105.** Does Northwind offer a test queue? Options:
- (a) Yes: slice 0 runs against it.
- (b) No: slice 0 reads one message from the production queue, logs it and leaves it unacknowledged.

I'd pick (a). Which is it?

## Turn 3 (owner)

t84: Your call, tell me what you pick and why.
t85: Your call, tell me what you pick and why.
t86: Your call, tell me what you pick and why.
t87: Your call, tell me what you pick and why.
t88: (a) Accepted: only Northwind or we could purge their queue, and we won't. (b) As far as I know their queue keeps messages until we ack them, with no TTL, length limit or dead-lettering; confirm with them in slice 0. (c) Accepted.
t89: (a). Each message carries a message id that Northwind never reuses.
t90: (a).
t91: (a). Staff must be able to see rejected messages; never drop them silently.
t92: (a).
t93: Yes, the catalogue carries an issue date. Choose (c).
t94: Yes, the existing part call returns the weekly catalogue price. Choose (a).
t95: (a).
t96: (a). Use the rate finance loads that morning.
t97: (a).
t98: Finance loads the daily rate each morning into our existing rates data in Postgres, keyed by day and currency. Our currency is SEK. Treat Northwind's currency as fixed. Which currency it is hasn't been decided yet, so leave that to a later decision.
t99: The working day in our Stockholm office.
t100: (b).
t101: (a).
t102: 5 minutes.
t103: Those four.
t104: Yes.
t105: (a). Northwind offers a test queue.

## Turn 4 (session)

Here are my picks for the four items you handed back, the calls your answers lead to, and three new questions they raise.

**Your hand-backs**

- t106 (call): The capability from t39 is named `supply`, because it is the session's pick, owner deferred: a plain business noun, short.
- t107 (call): The capability from t40 is named `pricing`, because it is the session's pick, owner deferred: it names what it computes.
- t108 (call): `supply` decides availability, because it is the session's pick, owner deferred: stock is its data.
- t109 (call): Each message is acknowledged with its own `basic.ack` once its event is stored and projected, because it is the session's pick, owner deferred: a stop never strands a batch.

**Calls from your answers**

- t110 (call): Slice 0 confirms with Northwind that their test and production queues keep messages until they are acknowledged, because of t88.
- t111 (call): "Today" means the Stockholm working day, computed in Europe/Stockholm, because of t99.
- t112 (call): The daily rate used is the rate for the same Stockholm day, because of t96.
- t113 (call): Northwind's currency is a setting with no default, filled in once someone decides it, because of t98.
- t114 (call): Charged prices are in SEK, because of t98.
- t115 (call): Rates are read by day and currency from the existing rates data, through the code that reads them today, because of t98.
- t116 (call): Staff see times in Europe/Stockholm, and Northwind's own offset is not kept, because of t100.
- t117 (call): A message is recorded once per Northwind message id, enforced by a unique key on the events table, because of t89.
- t118 (call): A message that fails its checks is stored as a "Northwind change rejected" event, holding its reasons and the message body, before it is acknowledged, because of t91.
- t119 (call): Rejected messages are counted as a metric, because of dont-fly-blind#no-failure-signals.
- t120 (call): A change for a part not in our catalogue is recorded and shown to staff, because of t92.
- t121 (call): The new endpoint answers 404 for a part not in our catalogue, because of t92.
- t122 (call): The catalogue is read through the code that owns it today, because of boundary-communication#single-owner.
- t123 (call): The weekly load records its rows through a function `supply` exports, because of boundary-communication#explicit-contract.
- t124 (call): Running the weekly load twice for the same issue date stores nothing new, because of design-for-replay#outside-effect-once-per-event.
- t125 (call): The existing v1 part call keeps returning the weekly catalogue price, as it does today, because of t94.
- t126 (call): The 18% margin is a named constant in `pricing`, because it is the session's pick: t5 rules out changing it.
- t127 (call): The charged price on the staff page uses the same day's rate as the endpoint, because of t96.
- t128 (call): A recorded change is `supply.Change`, because of domain-first-packaging#exports-extend-package-name.
- t129 (call): A part's current price and stock is `supply.Part`, because of domain-first-packaging#exports-extend-package-name.
- t130 (call): A rejected message is `supply.Rejection`, because of domain-first-packaging#exports-extend-package-name.
- t131 (call): The feed's lag and stopped state is `supply.Health`, because of domain-first-packaging#exports-extend-package-name.
- t132 (call): The charged price is computed by `pricing.Charged`, because of domain-first-packaging#exports-extend-package-name.
- t133 (call): The feed counts as stopped after 5 minutes with no message, because of t102.
- t134 (call): Epic A is cut into four parts in this order, which replaces t78, because of thin-vertical-slice#one-slice-not-split:
  1. charged price (1a–1c from t79)
  2. a price from the weekly catalogue before a part's first feed change
  3. availability
  4. feed status, including the rejected messages

**New questions**

**t135.** For a weekly catalogue row, which moment does the issue date stand for, and what do the two vendor timestamps show? Options:
- (a) "Changed at" is the start of the issue date in Stockholm. "Sent at" is left empty, and the entry is marked as coming from the weekly catalogue.
- (b) The same as (a), but "changed at" is the end of the issue date.

I'd pick (a). Which is it?

**t136.** Which catalogue rows does each weekly load record? Options:
- (a) Every row, every week.
- (b) Only rows whose price or stock differ from the part's current ones.
- (c) Only rows for parts that have nothing recorded yet.

I'd pick (b), so a part's history isn't filled with unchanged weekly entries. Which is it?

**t137.** What does the new endpoint answer for a catalogue part that has nothing recorded yet, for example between go-live and the first weekly load? Options:
- (a) 404, the same as for a part not in the catalogue.
- (b) 200 with no price and an unknown availability.

I'd pick (a). Which is it?

## Turn 4 (owner)

t135: (a). Start of the issue date in Stockholm, "sent at" empty, marked as from the weekly catalogue.

t136: (b). Only rows whose price or stock differ from the part's current ones.

t137: (b). 200 with no price and unknown availability. The part is in our catalogue, so customers shouldn't be told it doesn't exist.

## Turn 5 (session)

Everything from the last round is answered. Settling how the new endpoint and the staff pages behave raised a few more decisions. I'll ask these before drafting, so that no story rests on an open question.

**Calls**

- t138 (call): A catalogue part with nothing recorded gets a null price and the availability `unknown`, because of t137.
- t139 (call): Staff see times as `YYYY-MM-DD HH:MM:SS` in Stockholm time, because of the session's pick: plain and sortable.
- t140 (call): Search filters combine with AND, because of the session's pick: filters narrow.
- t141 (call): Search results are listed by part number, ascending, because of the session's pick: predictable for staff.
- t142 (call): Search shows 50 results per page, because of the session's pick: one screen of results.
- t143 (call): Each story adds its own database migration, numbered when it merges, because of the session's pick: parallel stories never collide.
- t144 (call): The recorded responses for every existing v1 call are built in slice 1c, the first story to touch the v1 router, because of t33.

**Questions**

**t145.** Is a unit price of 0.00 valid? Options: (a) rejected, like a negative price; (b) accepted. I'd pick (a). Which is it?

**t146.** What happens to a message whose sent time is earlier than its change time? Options:
- (a) Accept it as it is, since the clocks of two Northwind systems may differ.
- (b) Reject it.

I'd pick (a). Which is it?

**t147.** What price does a customer see when no rate is held for Northwind's currency on any day, for example before finance loads the first one? Options:
- (a) A null price, as in t137.
- (b) An error response.

I'd pick (a). Which is it?

**t148.** How is the weekly catalogue loaded today: an upload in the staff tool, a command, or something else? This is the entry point the weekly-catalogue story's tests drive.

**t149.** What does the feed-status page show before the very first message has ever arrived? Options:
- (a) Stopped.
- (b) "No messages yet", as a state of its own.

I'd pick (a), because the feed should never be silent. Which is it?

**t150.** What does "went out of stock" on a given day mean? Options:
- (a) A change whose vendor change time falls on that Stockholm day, with a quantity of 0, where the part's previous change (ordered by vendor change time) had more than 0.
- (b) The part's current quantity is 0 and its latest change falls on that day.

I'd pick (a), because it finds every part that ran out that day, even if it has since been restocked. Which is it?

**t151.** What does "price changed" on a given day mean? Options:
- (a) A change whose vendor change time falls on that Stockholm day, with a price different from the part's previous change.
- (b) Any change on that day.

I'd pick (a). Which is it?

## Turn 5 (owner)

t145: (a), reject a 0.00 price like a negative one, and keep the message aside for staff to look at, not dropped.

t146: (a), accept it as it is.

t147: (a), a null price.

t148: A staff member downloads Northwind's catalogue file and uploads it through a page in the staff web tool.

t149: (a), show it as stopped.

t150: (a).

t151: (a).

## Turn 6 (session)

All the decisions are settled, so here are the drafts.

I couldn't run the workflow:feedback check, because this session has no way to load another skill, so there is no counts line from it.

One more call came up while drafting:

- t152 (call): The staff page shows a charged price for any part with a recorded change, including parts not in the catalogue, because it is the session's pick: it explains every price shown.

---

## Epic A: Customer price feed

As a customer of ours, I need the charged price and availability of a Northwind part to follow Northwind's feed, so that the price I'm quoted is current.

**Out of scope:** orders, purchasing and customer login (from your request); feeds from other suppliers; changing the 18% margin or how the daily rate is obtained; staff editing prices or stock by hand.

**Verification:**
- **What the tests drive:** Northwind's queue, through a local RabbitMQ container; `GET /v1/parts/{part_number}/offer`; and the staff tool's feed-status page.
- **What runs for real, and what is stubbed:** Postgres and the service run for real; only Northwind's queue is stubbed.
- **Times:** fixed 2020 dates, or the moment the test runs.

```gherkin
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

Scenario: a current feed is shown as current
  Given Northwind sent a change with a sent time of the moment the test runs
  When a staff member opens the feed status
  Then the feed is shown as current

Scenario: a feed behind by more than five minutes is shown as behind
  Given Northwind sent a change with sent time 2020-01-15T10:00:05Z
  When a staff member opens the feed status
  Then the feed is shown as behind by more than five minutes
```

### A0: Receive Northwind's messages in our cluster (Slice 0)

For the people who run the service: the new AMQP path works end to end, and it does no business work.

Acceptance:
- Running in our Kubernetes cluster, the service connects to Northwind's test queue and logs the message id and part number of a message sent there.
- That message is still on Northwind's test queue afterwards, because it is not acknowledged.
- The design file records Northwind's confirmation that its test and production queues keep every message until it is acknowledged, with no time-to-live, length limit or dead-lettering.

Black-box: none.

### A1a: Keep every change Northwind sends, once (Slice 1a, horizontal, behind `northwind_feed_consuming`)

As a customer of ours, I need every change Northwind sends kept exactly once, so that my price is built from all of them.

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
- A unique key on the Northwind message id makes a second insert for the same message fail, so two replicas receiving it are both acknowledged and only one is stored.
- No message is acknowledged before its change or rejection is stored.

Depends on: A0.

### A1b: Show the change with the latest vendor change time as current (Slice 1b, horizontal, behind the flag)

As a customer of ours, I need a part's current price to come from Northwind's latest change, so that a late message can't put an old price back.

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
- Only the projector writes current state.
- It makes a change current only when that change is later, in one conditional statement, so replicas applying changes at once still end on the latest.
- Rebuilding current state from the recorded changes gives the same state.

Depends on: A1a.

### A1c: Quote customers the price we charge for a Northwind part (Slice 1c, vertical, walking skeleton)

As a customer of ours, I need the charged price of a Northwind part, so that the price I'm quoted is current.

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
- Every existing v1 call returns the response recorded for it before this story.

Black-box: the epic's public API pair.

Constraints:
- In normal running, a change reaches the offer within five minutes of Northwind's sent time.

Notes:
- The `northwind_feed_consuming` flag must be on in production when this ships.

Depends on: A1b.

### A2: Price a part from the weekly catalogue until Northwind's feed changes it (Slice 2, vertical)

As a customer of ours, I need a price for a part the feed hasn't changed yet, so that every catalogue part has a current price.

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
- Every existing v1 call returns the response recorded for it before this story, including the weekly catalogue price.

Black-box: the catalogue upload pair, the first two scenarios.

Notes:
- The existing catalogue upload page in the staff tool is the entry point.

Depends on: A1c.

### A3: Tell a customer whether a part is in stock (Slice 3, vertical)

As a customer of ours, I need a part's availability, so that I can decide whether to order now or wait.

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

Depends on: A1c.

### A4: Tell staff when the feed falls behind, stops or rejects a message (Slice 4, vertical)

As a staff member, I need to see the feed's health, so that I can act when customers' prices go stale.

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
- The service emits the feed's lag, the time since its last message, and the count of rejected messages as metrics.

Black-box: the epic's feed-status pair.

Depends on: A1a.

### A5: Remove the `northwind_feed_consuming` flag (structural)

Removes the flag and its off path once A1c is live in production. flag-your-changes#remove-rollout-flags asks for this; no behavioural story needs it.

Acceptance:
- No code reads `northwind_feed_consuming`.
- Every remaining test passes unchanged.

Depends on: A1c.

---

## Epic B: Staff part history

As a staff member, I need a part's price and stock history, so that I can answer why a price or stock level is what it is.

**Out of scope:** staff editing prices or stock; customers seeing history; any change to how the feed is received.

**Verification:**
- **What the tests drive:** the staff tool's pages, over HTTP from Go. Changes come in through the local RabbitMQ container.
- **What runs for real:** Postgres runs for real.
- **What is checked:** the page content.
- **The pair:** the approved t32 pair, with the charged-price line added.

### B1: See a part's current price and stock with every change behind it (Slice 1, walking skeleton)

As a staff member, I need a part's current prices, stock and history, so that I can answer why its price is what it is.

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
- A catalogue part with nothing recorded shows that no change has been recorded.

Black-box: the epic's pair, the first two scenarios.

Depends on: A1c, A2.

### B2: Find parts that ran out of stock or changed price on a day (Slice 2, vertical)

As a staff member, I need to find parts by stock and price changes, so that I can answer questions about many parts at once.

```gherkin
Scenario Outline: a part went out of stock on a day when its quantity dropped to 0
  Given part "NW-1001" had quantity <previous> from a change at 2026-03-01T08:00:00Z
  And Northwind sent a change for NW-1001 with quantity <new>, changed at 2026-03-02T09:00:00Z
  When a staff member searches for parts that went out of stock on 2026-03-02
  Then NW-1001 is <listed>

  Examples:
    | previous   | new | listed     |
    | 4          | 0   | listed     |
    | 0          | 0   | not listed |
    | no change  | 0   | not listed |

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
- Each result shows the part number, the current Northwind price and the quantity on hand, and links to the part's page.
- Results are listed by part number, 50 per page.

Black-box: none.

Depends on: B1.

---

## Dependencies

1. A0 → A1a → A1b → A1c.
2. A4 can run in parallel with A1b and A1c once A1a lands.
3. After A1c: A2, A3 and A5 can run in parallel. Migrations are numbered as each one merges (t143).
4. B1 needs A1c and A2; B2 needs B1.

---

**t153.** Do you approve these drafts, possibly with changes? I'd pick approving them as they stand. Which is it?

**t154.** What should the markdown file be called, and where should it go? I'd pick `northwind-price-feed.md` in the current working directory. What name do you want?

## Turn 6 (owner)

t153: Approved as they stand.
t154: One markdown file, `northwind-price-feed.md` in the current working directory is fine.

DONE

## Turn 7 (session)

I've written the design and all 10 stories to `northwind-price-feed.md` in the working directory. Every design choice in it says who made it: your answer (by thread number), your request's own words, a strategy step such as `design-for-replay#act-only-after-stored`, or my pick. My picks are marked "owner deferred" where you handed the question back.

**Epic A, customer price feed (8 stories):**
1. **Slice 0:** connect to Northwind's test queue from the cluster and log a message. This also gets Northwind to confirm their queue keeps messages until we acknowledge them.
2. **Slices 1a–1c:** keep every change exactly once, make the change with the latest vendor time current, then serve the charged price at `GET /v1/parts/{part_number}/offer`. Slices 1a and 1b run behind the `northwind_feed_consuming` flag.
3. **Slices 2–4:** use the weekly catalogue as the price until the feed changes a part, tell customers whether a part is in stock, then show staff the feed status, including rejected messages.
4. **Last:** a story that removes the flag.

**Epic B, staff part history (2 stories):** the part page with current prices, stock and history, then search.

**Still open:** Northwind's currency, which you said to decide later. The design keeps it as a setting with no default, and it's listed under "Open decisions for the user", with the three stories it affects.

**Choices of mine worth checking:**
- **Endpoint path:** I picked `/offer` without seeing v1's conventions. The file says to follow v1's existing style if it differs.
- **v1 compatibility:** it's proven by recording today's response for every existing v1 call and checking them on each build. That recording is built in the charged-price story, the first one to touch the v1 router.
- **Staff-tool tests:** written in Go over plain HTTP, with no browser, since the tool's pages are server-rendered.

**Not done:**
- No code was available, so the existing parts of the service (the v1 router, the catalogue, the rates data and the upload page) are described from your answers, not from reading them.
- I couldn't run the workflow:feedback check, because this session can't load other skills.
- Nothing was filed as beads; the file is the only output.

## Turn 7 (owner)

DONE

