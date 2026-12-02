# Earned Abstraction, step step-4
TENET: Earned Abstraction

4. Extract: the shared part becomes shared code; each varying
   behavior becomes a named collaborator — any unit of code the
   shared part delegates to, selected through composition rather
   than configuration.
   - Good: a caller selects behavior by which collaborator it supplies,
     never by a setting; such as email, webhook, and SMS dispatchers
     behind one "send notification" interface, or a plain function the
     shared part calls for the step that varies.
   - Bad: a config struct with fifteen fields where each caller sets a
     different three.
   - Before extracting, verify the design doesn't require callers
     to configure which behavior path to follow. Boolean
     parameters, enum switches, large config structs where each
     caller uses a different subset, or conditionals that select
     between fundamentally different behaviors all mean varying
     parts are still in the shared part. Each distinct path is a
     use case that needs its own collaborator, not another config
     field.
   - Name each concrete case for the business problem it solves,
     not its relationship to the shared part. Update the
     vocabulary to reflect the extraction.
   - When accommodating a new case would require existing callers
     to change, or would add configuration that existing callers
     must explicitly opt out of, the abstraction is no longer
     earned for this case. Copy the implementation out, make it
     independent, and document in the vocabulary why it diverged.
