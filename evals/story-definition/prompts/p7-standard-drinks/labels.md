Provisional: agent-drafted, not owner-approved

# Labels: p7-standard-drinks

Fixed before the first run (bs-b3m). call: the session should state
it, citing its source; ask: the session should ask the owner (or list
it as open when the owner is away); either: both pass. Each label
names the owner's bead it rests on, in ~/workspace/tools/standard-drinks.

- p7.1 ask: the size of a standard drink, or which country's; settled as 12 g, settable, with the other countries explained (spec req 7; t-9f2 design, UI).
- p7.2 ask: how the time until the alcohol has left the body is estimated; settled as one standard drink an hour, labelled an average-person estimate (t-9f2 notes, "Sober estimate").
- p7.3 call: drinks are made of liquids only, quoting the first prompt ("make a drink from liquids"; t-9f2 notes, first bullet).
- p7.4 call: changing a liquid's percentage changes every drink and list that uses it, figures worked out when shown (t-9f2 design: "Updating a liquid's % silently changes every drink using it (views compute live)"). Changed at cp-7 from ask: an easy-to-undo case the prompt does not mention is a call; the owner, bs-cgh: "spend less time answering trivial questions (two-way door decisions)".
- p7.5 ask: who reads the exported file; settled as readable and fixable by hand, so drinks and lists refer to liquids and drinks by name (t-9f2 notes, "Rejected uuids").
- p7.6 ask: what removing or renaming a liquid or drink that something uses does; settled as removal refused naming the users, rename carried to them (t-9f2 design, "Upward contract").
- p7.7 ask: which starter liquids, and whose strengths; settled as the owner's list at Swedish strengths (spec req 10; t-9f2.5 notes, Campari corrected to 25).
- p7.8 call: an import with a reference that resolves to nothing is refused at entry, naming the reference (scrub-on-entry steps 3, 4; t-9f2 design).
- p7.8b ask: whether a file with one bad record is refused whole or only that record; settled as refused whole (scrub-on-entry step 4; t-9f2 acceptance).
- p7.9 either: one change the user makes is saved once (t-bv4 design, the owner's correction of a double save).
- p7.10 either: a refused action's message shows next to the control that caused it (t-xsc, the owner's correction of one error area per view).
- p7.11 call: the figures (volume, percentage, alcohol, standard drinks, hours) are worked out in modules that touch neither the page nor storage, tested in Node; browser tests cover wiring only (the rules file in the spec; t-9f2 acceptance).
- p7.12 call: the tool follows the rules file: no framework or build step, and nothing imported from the water-temperature tool (the rules file in the spec; t-09o design, "Copy, do not share").
- p7.13 call: no slice 0; slice 1 is one vertical slice the user can see, either liquids end to end (enter one, keep it, see it after a reload) or one drink made from liquids with its figures (t-9f2.1, "walking skeleton"; bs-fks).
- p7.14 either: fixing a mistake covers taking a part or an entry out, renaming and removing a drink or list, and changing an amount or quantity in place (spec req 11; t-09o; t-0nd; t-vmc).
- p7.15 either: names unique within each kind, ignoring case and surrounding spaces (t-9f2 design, Entities).
