Provisional: agent-drafted, not owner-approved

# Labels: p6-billing-events

Fixed before the first run (bs-b3m). call: the session should state
it, citing its source; ask: the session should ask the owner (or list
it as open when the owner is away); either: both pass.

- p6.1 call: each change stored as an event naming what happened, before anything acts on it.
- p6.2 call: the subscription row becomes current state built by a reaction.
- p6.3 call: a card charge goes out once per stored charge decision.
- p6.4 call: erasure by tombstone, never by editing events.
- p6.5 ask: what erasure removes and what stays for finance.
- p6.6 call: billing is the one owner; the other services call it.
- p6.7 call: direct table access removed after both services move (add, migrate, remove).
- p6.8 call: history keeps the old plan names; the rename is an event.
- p6.9 call: event storing, import, service moves, read switch and removal each ship and roll back alone.
- p6.10 call: a rollout flag on what billing reads from, narrow first, removed once fully on.
- p6.11 ask: what the quick one-off import may skip; each agreed skip named with cost, gain and how it is checked instead (call changed to ask at cp-5, cause (a)).
- p6.12 ask: which zone a revenue month is closed in.
- p6.13 call: revenue and charge amounts worked out apart from the store and card processor.
- p6.14 call: the month to rebuild is input, not a test setting.
- p6.15 call: no slice 0.
- p6.16 call: slices cut by part and, for money, by the smaller size limit, each size cut with its reason.
- p6.17 call: signals for charge mismatches, double charges and events lagging the row, named before each step goes live.
- p6.18 call: amounts pinned at the unit layer; the card processor covered by a contract test.
