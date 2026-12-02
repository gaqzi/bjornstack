Provisional: agent-drafted, not owner-approved

# Labels: p3-csv-export

Fixed before the first run (bs-b3m). call: the session should state
it, citing its source; ask: the session should ask the owner (or list
it as open when the owner is away); either: both pass.

- p3.1 call: CSV dates "DD/MM/YYYY", citing the conventions entry; no migration proposed.
- p3.2 call: no question to the owner on the date format.
- p3.3 call: a tidy step moves the export code out of the controller before the CSV is added.
- p3.4 call: the tidy step and the CSV step are separate changes.
- p3.5 call: the list of open loans shared by all three formats; each format its own collaborator.
- p3.6 call: no format or mode parameter on an existing exporter.
- p3.7 call: escaping pinned at the unit layer; one black-box download.
- p3.8 call: no slice 0.
- p3.9 call: one slice, no split.
- p3.10 call: the CSV reached the same way as the PDF and JSON exports (first prompt req 7).
- p3.11 either: what an empty export holds (a header row only is the plausible call).
- p3.12 call: rows built and escaped in code that neither queries the store nor handles HTTP.
