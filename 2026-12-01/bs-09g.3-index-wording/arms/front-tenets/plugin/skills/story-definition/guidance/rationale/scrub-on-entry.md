# Scrub on Entry: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### The refined Postel's Law

Postel's original "be liberal in what you accept" has been widely misapplied
as "accept anything and hope for the best." This strategy refines it: be
strict about values you depend on (an enum you don't recognize in a field
you act on is unsafe), and don't model what you don't use. The acted-on vs.
not-acted-on classification is the mechanism that makes this distinction
operational. The practical effect is that upstream can add fields freely —
your boundary won't reject them because you never inspect them — but your
domain stays focused on what it actually needs.

### Why collect then reject

Step 4 reports every violation in a record before rejecting. This is a
kindness to your users: discovering one error, fixing it, resubmitting, and
discovering another is a miserable experience. A single rejection that
surfaces every problem lets them fix everything in one pass. This is still
failing early and loud — you're just being loud about *everything* at once
rather than drip-feeding errors.

Collecting is for violations only. A violation is a fact about the input,
and one bad field does not stop the next from being checked. An
operational failure, such as a full disk, a refused connection or a lookup
service that does not answer, is a fact about the system, not the input:
later checks that need the same system would hit it again. A lookup that
answers "no such product" has found a violation; a lookup that cannot
answer has failed. A retry around the call itself, where the project has
one, may try first; once it gives up, checking stops. The failure's detail
is for the people who run the system; an end user sees only a general
message, such as "Unknown system error, please try again later".

A large input, such as a file of thousands of rows, can fail in thousands
of places. How many records to show depends on who reads the rejection:
a program calling an API can take every error and sort them itself, while
a person uploading a file is better served by the first few. Ten records
can be a lot in one place and a hundred too few in another, so 20 is
only a default; a project that needs another number records it in
`.bjornstack/conventions.md`. The cap keeps the rejection readable;
saying how many errors were found after checking how many records, and
how many are shown, keeps it honest, since the caller knows how much is
left and whether checking stopped early. The cap falls between
records, never inside one, so each record shown can be fixed in one go.

Stopping the checking itself early is a separate call. When checking is
expensive and a large share of the records so far have failed, the input
is likely wrong as a whole, such as the wrong file or shifted columns, and
checking the rest only repeats the same error: stop between records, and
say how many errors you found after checking how many records.

### Why all or nothing

When a rejection saves nothing, the caller fixes the input and sends it
again as it is. When part of it was saved, the caller must work out
which records went in and send only the rest, or the receiver must
accept the same record twice without harm. Either is work, so it is
worth doing only when the owner wants valid records through despite
bad ones, such as a nightly feed where one bad row should not hold
back the rest. One transaction keeps it so when the save itself fails
part way: a full disk at row 600 leaves nothing saved, and the caller
sends the whole input again. An email, a charge or any other reaction
to the saved records happens after the save, never inside it, as
Design for Replay describes.

### Pass-through services

Step 5 says discard what you don't act on. The exception is services that
explicitly act as relays — forwarding payloads to downstream consumers. In
that case, preserving unknown fields is a domain requirement (the relay's
job is to pass data through). But this is a specific architectural choice,
not the default. Most services should keep their domain objects tight: only
fields they use.

### The pristine interior

Step 6 creates a hard boundary: before it, data is untrusted; after it,
data is clean. This is DDD's anti-corruption layer concept. The payoff is
that every function inside the domain can assume its inputs are valid — no
nil-checks "just in case," no defensive coercions. If domain logic contains
defensive checks for data that came through a boundary, either the boundary
validation is incomplete or the domain doesn't trust it. Both are bugs.

### Relationship to Unit Testing

In the Compute or Coordinate model, boundary validation is computation —
pure input-to-result logic that can be tested without collaborators. The
coordinator calls the validator, then acts on the result. This means
validation logic gets thorough unit tests (many edge cases, data-driven)
while the coordinator test only needs to verify that invalid input causes
rejection — not re-test every validation rule.

### Relationship to Domain-First Packaging

Where the boundary lives in the package structure matters. Validation code
belongs at the package boundary — the entry point that external callers
use. It should not be scattered through internal domain logic. The domain
package's public API accepts domain types (already validated); the boundary
adapter accepts external types and converts them.

### Cross-references

- **UTC Computation**: the entry point where this strategy builds the
  domain object is also where UTC Computation converts every instant,
  the current time included, to UTC (its step 2), so the domain object
  holds UTC from the start, plus any offset that step keeps beside an
  instant.
