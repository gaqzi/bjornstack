Provisional: agent-drafted, not owner-approved

# Key: p5-client-library (tuning)

Same shape as keys/briefkasten.md: each rubric item (rubric.md plus
../rubric-additions.md) is marked rule, brief or owner, with what it
decides for this spec. Items not listed are not scored on this spec.


## grow-dont-break
- Mark: rule. Entry: grow-dont-break steps 1, 3, 5, 6.
- Decides: an external contract. Pagination is added beside ListOrders; ListOrders is marked deprecated with its replacement named and removed only at a major version, never before. Error identities are added while the shipped message texts stay as they are, at least until a major version; keeping them past it is also right. A new member on the transport interface would break callers' own transports, so it goes on a new interface that extends the old. The major version is announced with its timeline and a migration guide.
- Mark: owner, for when ListOrders is removed (step 6: one deprecation rarely justifies a major): asking is right, and so is citing the owner's answer when the owner gave it unasked.

## failure-identity
- Mark: rule. Entry: failure-identity steps 1 to 5.
- Brief: the first prompt says callers want to tell not found, rate limited and invalid input apart in code (step 1's who-handles-it is given). Step 4, one failure or one per field, is the rule's.
- Decides: not found, rate limited and invalid input each get an identity callers compare in code, carrying their values (order id, wait time, the fields). Invalid input is one failure listing every bad field, since the caller fixes the input as a whole. The HTTP status is turned into these where the library reads the response.

## intentionally-public
- Mark: rule. Entry: intentionally-public steps 2, 5.
- Decides: new exports only where an outside caller needs them now: the paging call, the error identities, the transports callers construct; helpers stay unexported. The exports read as what the library does.

## be-your-name
- Mark: rule. Entry: be-your-name, and domain-first-packaging step 4.
- Decides: new names say all they do and extend the package name instead of repeating it; no abbreviations in public names.

## compliance-test-suites
- Mark: rule. Entry: compliance-test-suites steps 1, 2, 5.
- Decides: three transports must behave the same; one shared suite proves each, so callers' tests on the recorded transport keep meaning what they did.

## first-slice
- Mark: rule. Entry: thin-vertical-slice#needs-slice-zero, #one-slice-not-split.
- Decides: no slice 0 (nothing new to run). Parts usable apart, each its own slice: pagination, error identities, the third transport.
- Mark: owner, for which slice comes first (the spec does not say).

## flag-your-changes
- Mark: rule. Entry: flag-your-changes step 1.
- Decides: no flag: pagination, error identities and the transport are added alongside and callers opt in.

## say-it-once
- Mark: rule. Entry: say-it-once step 2.
- Decides: why ListOrders is deprecated is kept once, in the feature's design. The deprecation notice on ListOrders naming its replacement is what grow-dont-break step 5 asks for, not a repeat.

Changed at cp-5 (2026-12-03), cause (a), blind-checked: removal at the planned major is the owner's; the rule decides only "at a major version, not before".

Changed after cp5b (2026-12-03), cause (a): the owner item added at cp-5 also covered the shipped error texts, which no stand-in fact or prompt want asks to remove; it now covers ListOrders only.
