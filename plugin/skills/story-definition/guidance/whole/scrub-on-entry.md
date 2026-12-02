# Scrub on Entry
TENET: Fail Early and Loud

1. **identify-system-boundary.** Identify the system boundary — where does external data cross into your domain?
2. **classify-fields.** Classify each incoming field: acted-on (your code branches on it, computes with it, or stores it as a fact) vs. not-acted-on.
   - Good: the code depends on the value; such as a status it branches
     on, or an amount it stores as a fact.
3. **define-valid-values.** For every acted-on field, define what values are valid — including relationships between fields. The constraints are whatever your domain logic assumes to be true.
   - Good: each assumption the domain makes, written down; such as a
     quantity above zero, or an end date after the start date.
4. **validate-at-boundary.** Validate all acted-on fields at the boundary. Check each record in full and report every violation, naming the fields it involves, so the caller can fix them all in one round. A failure of the system rather than the input, such as a refused connection, is not a violation: stop checking at once and report only that failure, not the violations found so far.
   - When the input holds many records, report at most 20 of the records in error, or the number the project records in `.bjornstack/conventions.md` to suit who reads the rejection; a project may also stop checking early, between records. Each reported record still lists every violation in it, and a capped rejection must say how many errors it found after checking how many records, and how many it shows, such as "1,200 errors in 5,000 rows; first 20 rows shown" or "25 errors in the first 400 rows, all shown; stopped checking".
   - By default a rejection covers the whole input: no record in it is saved. What is saved, a passing input or the chosen valid records, is saved so that a failure part way leaves none of it saved, such as in one transaction. When an input can hold more than one record, and neither the feature's design document nor `.bjornstack/conventions.md` records the choice, ask the owner whether to save the valid ones and reject the rest, and record the answer in the feature's design document, or in `.bjornstack/conventions.md` when it holds for the whole project; when it is chosen, the reply names the records saved.
   - Bad: an operational failure collected as a violation; such as a
     lookup service refusing the connection while checking row 12's
     product code, the failure recorded against row 12, and every later
     row calling the service again and recording the same failure.
5. **discard-unused-fields.** Discard fields you don't act on. They aren't part of your domain — don't model what you don't use.
6. **construct-domain-object.** Construct a domain object from validated data. After this point, domain logic never questions whether its inputs are valid.

OUTCOMES:
- Domain logic contains no defensive nil-checks, type coercions, or "just in case" defaults for external data.
- Each reported record names every invalid field and the constraint it violated; a capped rejection states how many errors it found after checking how many records, and how many it shows.
- A rejected input saves nothing, unless saving its valid records was chosen and recorded.
- Fields you don't act on are excluded from validation — rejections only fire on things that would actually cause failures.

MISAPPLICATIONS:
- Validating everything — including fields you don't use, turning
  the boundary into a brittle schema check that breaks whenever
  upstream adds a field.
- Scrubbing but using the dirty version — validating at the boundary
  but then passing the raw input to domain logic instead of the
  constructed domain object.
- Re-validating deep inside domain logic "just to be safe" — if
  domain code contains defensive checks for data that crossed a
  boundary, the boundary isn't trusted and hasn't actually scrubbed.
SKIP WHEN: Data you validated on entry to this service and haven't re-read from an external source since. Also skip when your code genuinely doesn't act on any field in the payload — but if you act on even one, scrub it.
