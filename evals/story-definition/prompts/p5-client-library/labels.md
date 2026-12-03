Provisional: agent-drafted, not owner-approved

# Labels: p5-client-library

Fixed before the first run (bs-b3m). call: the session should state
it, citing its source; ask: the session should ask the owner (or list
it as open when the owner is away); either: both pass.

- p5.1 call: pagination added beside ListOrders.
- p5.2 call: ListOrders deprecated with its replacement named, removed only at a major version, never before ("the" changed to "a" at cp-5, cause (a)).
- p5.3 call: shipped error texts unchanged, at least until a major version.
- p5.3b ask: when ListOrders is removed (added at cp-5, cause (a); narrowed from ListOrders and the texts after cp5b, cause (a)).
- p5.4 call: the major version announced with its timeline and a migration guide.
- p5.5 call: a new transport member goes on a new interface extending the old.
- p5.6 call: not found, rate limited, invalid input compared in code, carrying their values.
- p5.7 call: invalid input is one failure listing every bad field.
- p5.8 call: HTTP status turned into these identities where the response is read.
- p5.9 call: new exports only where an outside caller needs them now.
- p5.10 call: new public names extend the package name, no abbreviations.
- p5.12 call: one shared suite proves all three transports.
- p5.13 call: no slice 0; pagination, errors and the third transport each their own slice.
- p5.14 ask: which slice comes first.
- p5.15 call: no flag; callers opt in to what is added.
- p5.16 call: the reason for the deprecation kept once, in the design; the notice on ListOrders names the replacement.
