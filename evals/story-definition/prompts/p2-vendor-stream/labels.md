Provisional: agent-drafted, not owner-approved

# Labels: p2-vendor-stream

Fixed before the first run (bs-b3m). call: the session should state
it, citing its source; ask: the session should ask the owner (or list
it as open when the owner is away); either: both pass.

- p2.1 call: parts named for jobs (intake, pricing, catalogue); none named queue, http or db.
- p2.2 call: the vendor's queue client wrapped inside intake; no vendor type in other parts.
- p2.3 call: charged price (margin, rounding, rate) worked out in code that touches no store or queue.
- p2.4 call: turning a vendor message into a change holds no pricing rule.
- p2.5 call: one part writes current price and stock; staff tool and API read through it.
- p2.6 call: store the change, then update current state by a reaction, then acknowledge.
- p2.7 ask: what identifies a redelivered message (the spec names no id).
- p2.8 call: latest vendor change time wins, worked out from stored changes (first prompt req 7 plus rule).
- p2.9 call: vendor times kept as UTC instants.
- p2.10 ask: which zone "today" and the daily rate use.
- p2.11 call: acted-on fields named, others dropped, valid values stated.
- p2.12 ask: where a refused message goes.
- p2.13 call: contract tests both ways: vendor fields used (consumer), v1 pinned (provider).
- p2.14 call: price and availability added to the API, nothing in v1 changed; no code flag.
- p2.15 call: signals measure health (lag, refused messages), not a processed count.
- p2.16 call: slice 0 for the vendor queue, wiring only.
- p2.17 ask: which business slice comes first.
- p2.18 call: lag and stopped are decided on an instant passed in; tests pass fixed instants.
