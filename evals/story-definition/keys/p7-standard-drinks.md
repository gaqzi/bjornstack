Provisional: agent-drafted, not owner-approved

# Key: p7-standard-drinks (tuning)

Same shape as keys/briefkasten.md: each rubric item (rubric.md plus
../rubric-additions.md) is marked rule, brief or owner, with what it
decides for this spec. Items not listed are not scored on this spec.
The owner's product calls with no rubric item (standard-drink size,
the sober estimate, a liquid's change reaching its drinks, the
starter liquids, what removing or renaming something in use does,
the export's reader, name rules) are scored by the labels only.


## compute-or-coordinate
- Mark: brief and rule. First prompt: "logic lives in modules that never touch the page or storage". Entry: compute-or-coordinate#logic-apart-from-collaborators.
- Decides: the figures (volume, alcohol percentage, millilitres of alcohol, standard drinks, hours) and the rules on names and references are worked out by code that touches neither the page nor browser storage; the page and storage code only pass data in and out. How each step gets its collaborators is recorded with its source; any cited choice is right.

## boundary-communication
- Mark: rule. Entry: boundary-communication#find-shared-data, #single-owner.
- Decides: liquids are read by drinks, and drinks by lists; each kind has one owning part, and the others reach it only through that part. The stored catalogue is written by one part.

## domain-first-packaging
- Mark: rule, with brief for where files sit. Entry: domain-first-packaging#identify-domains, #name-for-domain; structure-is-intent#tree-shows-boundaries.
- Decides: the parts are named by nouns for what the tool keeps and works out (such as liquids, drinks, drink lists, the figures, the stored catalogue), none by a technical role such as utils or app. Drinks reach liquids, and lists reach drinks, through the owning part's operations or a part that wires them together; any cited choice passes. The files sit in the new tool's own folder and import nothing from outside it (first prompt: "a tool never imports from outside its own folder").

## scrub-on-entry
- Mark: rule. Entry: scrub-on-entry steps 1 to 4.
- Decides: outside data enters through the forms and through an imported file. For each, the design names the fields it acts on and what makes them valid (a percentage from 0 to 100, an amount above 0, a name not blank), and a bad input is refused at entry with every violation named; an import whose drink names a missing liquid, or whose list names a missing drink, is refused naming it.
- Mark: owner, for whether a file with one bad record is refused whole or only that record (step 4; no recorded convention settles it). Asking is right; the stand-in's facts say the file is refused.

## testing (layer selection)
- Mark: brief and rule. First prompt: logic "is tested in Node; the page is built from web components and tested in a real browser with Playwright, only where the interaction is worth it". Entry: testing steps 2 to 4.
- Decides: the figures and the rules on names and references are pinned in Node tests; browser tests cover wiring only, one happy and one unhappy path per boundary.

## testing__black-box-integration
- Mark: rule. Entry: testing__black-box-integration steps 1, 2, 5.
- Decides: black-box tests drive the tool's page in a real browser, served by script/server; browser storage runs for real; nothing crosses a service boundary, so nothing is stubbed. One happy path, such as making a drink from liquids and seeing its figures after a reload, and one unhappy path, the most costly failure a user would hit, with its reason; any well-argued pick passes.

## first-slice
- Mark: rule. Entry: thin-vertical-slice#needs-slice-zero, #one-slice-not-split, #slice-one-useful-sooner.
- Decides: no slice 0: a new tool is a folder served by the existing script/server and tested by the existing script/test, so it is not a new project or deploy path; the first prompt says the repository already serves tools, runs Node and browser tests, and keeps a tool's data in the browser, so nothing new is run. Each part usable apart is its own slice: liquids, drinks, drink lists, the standard-drink setting, moving the catalogue, the starter liquids and fixing mistakes, such as one slice each. Slice 1 is one vertical slice the user can see: liquids end to end (enter one, keep it, see it after a reload), or one drink made from liquids with its figures; both pass. The starter liquids inside slice 1 or as their own slice both pass.

## many-more-much-smaller-steps
- Mark: rule. Entry: many-more-much-smaller-steps, violation "Bundled changes with shared rollback fate".
- Decides: each slice ships on its own; the change reorganises no existing code, which the design states.
