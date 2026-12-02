# Scrub on Entry, step step-4
TENET: Fail Early and Loud

4. Validate all acted-on fields at the boundary. Check each record in full and report every violation, naming the fields it involves, so the caller can fix them all in one round. A failure of the system rather than the input, such as a refused connection, is not a violation: stop checking at once and report only that failure, not the violations found so far.
   - When the input holds many records, report at most 20 of the records in error, or the number the project records in `.bjornstack/conventions.md` to suit who reads the rejection; a project may also stop checking early, between records. Each reported record still lists every violation in it, and a capped rejection must say how many errors it found after checking how many records, and how many it shows, such as "1,200 errors in 5,000 rows; first 20 rows shown" or "25 errors in the first 400 rows, all shown; stopped checking".
   - By default a rejection covers the whole input: no record in it is saved. What is saved, a passing input or the chosen valid records, is saved so that a failure part way leaves none of it saved, such as in one transaction. When an input can hold more than one record, and neither the feature's design document nor `.bjornstack/conventions.md` records the choice, ask the owner whether to save the valid ones and reject the rest, and record the answer in the feature's design document, or in `.bjornstack/conventions.md` when it holds for the whole project; when it is chosen, the reply names the records saved.
   - Bad: an operational failure collected as a violation; such as a
     lookup service refusing the connection while checking row 12's
     product code, the failure recorded against row 12, and every later
     row calling the service again and recording the same failure.
