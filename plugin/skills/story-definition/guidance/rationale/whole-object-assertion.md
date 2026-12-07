# Whole-Object Assertion: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Why Fail Early and Loud, not Highlight the Difference

Both tenets are served by this technique, but FEAL is primary. The
motivation is that unchecked fields are silent failures — asserting on
2 fields when the object has 10 means 8 fields can silently corrupt
without any test noticing. That's the same failure mode as a swallowed
null: the bug exists, nothing told you.

Highlight the Difference is served secondarily through step 3: builders
make the expected value readable by showing only overrides. But Test
Data Builders already serves HTD as its primary strategy. Making WOA
also primary-HTD would create overlapping territory. With FEAL as
primary, the layering is clean: TDB provides the builder mechanism
(HTD), WOA provides the assertion technique that uses it (FEAL).

### The determinism hierarchy

The three approaches in step 2 form a hierarchy ordered by FEAL
coverage:

**Injection** checks the exact value. When you inject a fixed clock
that returns `2024-01-15T10:00:00Z`, the expected value contains that
exact timestamp. A bug that produces the wrong timestamp — off by one
hour, wrong timezone, stale cached value — fails the assertion.

**Capture-and-verify** checks validity plus structure. The real source
runs, so you can't predict the exact value in advance. But you verify
it's reasonable (non-zero, different from the input, within an expected
range) and then substitute it into the expected object. The whole-object
comparison still catches every other field. This is weaker than
injection — a bug that produces a plausible-but-wrong timestamp could
pass — but stronger than zeroing because you're still checking the value
has the right properties.

**Zeroing** checks only presence. A bug that produces the wrong
timestamp passes silently — you only verified non-zero. This is the
last resort for fields whose source is completely outside your control.

The escalation path in step 2 exists because the inject-vs-capture
boundary isn't always obvious. Code you own can almost always be
refactored to accept an injected source. Third-party code that
generates its own values (an SDK that timestamps its own requests)
genuinely can't be injected without wrapping the dependency. Capture
is the right middle ground — let the real source run, verify the
result, and continue with whole-object comparison.

A helper that combines capture, validate, and substitute into one
operation makes the capture-and-verify pattern mechanical. Without a
helper, these are three manual steps — and the validation step is the
one that gets forgotten. When it's forgotten, capture-and-verify
silently degrades to zeroing: the value is captured and substituted
but never actually checked. The helper prevents this by making the
validation inescapable.

### Structural over serialized comparison

Serialized comparison introduces false failures because serialized
formats and type systems draw different boundaries. Field ordering is
format-dependent (JSON objects are unordered by spec, strings are
ordered). Numeric representation varies (`1.0` vs `1`). Most
critically, serialized formats collapse or rearrange distinctions the
type system preserves — Go's zero value vs JSON's absent field,
TypeScript's `undefined` vs JSON's missing key, explicit `null` vs
omitted field. Structural comparison operates at the type level where
these distinctions are already resolved.

### Mutual reinforcement with Test Data Builders

WOA and TDB are mutually reinforcing but serve different tenets:

- **TDB → WOA**: Builders make whole-object assertion practical.
  Without builders, the expected value requires specifying every field
  inline — correct but noisy. Builders let the expected value show
  only overrides, making the assertion both complete (FEAL) and
  readable (HTD).
- **WOA → TDB**: Whole-object assertion is often the trigger that
  justifies extracting a builder. When a test needs a full expected
  object and inline construction is getting noisy across multiple
  tests, that's the signal from step 3's no-builder sub-bullet. WOA creates the
  demand that TDB fulfills.

TDB step 7 ("use builders for both test input and expected values")
and WOA step 3 aren't redundant. TDB step 7 says builders *can*
construct expected values. WOA step 3 says *why you'd want to* and
what the overrides represent (the operation's intended effect, not
arbitrary test data).

### Cross-references

- **Test Data Builders**: Step 7 provides the builder mechanism for
  expected values. WOA provides the FEAL motivation and the assertion
  technique.
- **Parameterized Test Structure**: Each row in a
  parameterized test uses whole-object assertion — the expected value
  per row is a builder with case-specific overrides.
- **Isolated Test Execution**: ITE step 3 prescribes deterministic
  factories. WOA step 2 extends the same tenet to assertion
  values — determinism isn't just for setup, it's for expectations
  too.
- **Unit Testing**: In a coordinator's unit test, step 1's compared
  value is the coordinator's output, and the expected value is built
  as step 3 says. What a double received becomes part of the
  compared value only as Unit Testing step 3.6 allows.
- **Black Box Integration**: A black-box test reads state held outside
  the code's own values only through the public interface (Black Box
  Integration step 1); step 1 here reads it through that interface
  into the expected value's shape.
