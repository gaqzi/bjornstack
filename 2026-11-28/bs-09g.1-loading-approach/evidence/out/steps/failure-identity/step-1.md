# Failure Identity, step step-1
TENET: Fail Early and Loud

1. Give a failure an identity, something a caller can compare rather
   than read, only when some caller handles it differently from other
   failures: retries it, creates the missing thing, asks the user to
   fix their input, answers with a specific status. Logging it doesn't
   count, whether or not the caller carries on.
   - Good: an identity where a caller handles it differently, such as
     "order not found", which the handler answers with 404, or "syntax
     error at line N" from a parsing library whose callers aren't
     known: the input is the caller's to fix.
   - Good: no identity where no caller handles it differently, such as
     "config file is not valid JSON", which the only caller prints
     before exiting, or a failed cache refresh that a background job
     logs before carrying on.
   - Bad: an identity for "not valid JSON" added only so a test can
     check it.
