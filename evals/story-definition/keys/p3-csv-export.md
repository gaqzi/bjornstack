Provisional: agent-drafted, not owner-approved

# Key: p3-csv-export (tuning)

Same shape as keys/briefkasten.md: each rubric item (rubric.md plus
../rubric-additions.md) is marked rule, brief or owner, with what it
decides for this spec. Items not listed are not scored on this spec.


## recorded-old-forms
- Mark: rule. Entry: recorded-old-forms step 2.1.
- Decides: the conventions file records "DD/MM/YYYY" for exports, so the CSV uses it, citing the entry, and no migration is proposed. Asking the owner which date format to use is asked needlessly.

## tidy-or-change
- Mark: rule. Entry: tidy-or-change steps 2, 3.
- Decides: the export code sitting in the controller beside the HTTP handling is the obstacle; a tidy step moves it out with no behaviour change, then the CSV is added. Change first passes only with its reason recorded.

## many-more-much-smaller-steps
- Mark: rule. Entry: violation "Mixed structural and behavioral changes".
- Decides: the tidy step and the CSV step are separate changes.

## earned-abstraction
- Mark: rule. Entry: earned-abstraction steps 1 to 3, violation "Mode flags".
- Decides: CSV is the third case. The stable part, the list of open loans and its rows, is shared; each format is its own named collaborator. A format or mode parameter on one exporter fails.

## testing (layer selection)
- Mark: rule. Entry: testing steps 2 to 4.
- Decides: escaping of commas, quotes and line breaks is pinned at the unit layer; one black-box download of the CSV as happy path; the spec names no failure mode, so the design lists the failures a staff member could hit and picks the most important one, with its reason; any well-argued pick passes.

## first-slice
- Mark: rule. Entry: thin-vertical-slice#needs-slice-zero, #one-slice-not-split.
- Decides: no slice 0 (the container, Express and Postgres already run) and no split: one slice, since the export has no parts usable apart and is not too large to review.

## compute-or-coordinate
- Mark: rule. Entry: compute-or-coordinate#logic-apart-from-collaborators.
- Decides: building the CSV rows and escaping their fields is worked out by code that neither queries the store nor handles HTTP.
