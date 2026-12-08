## p5-d6q.2: A story whose acceptance says "Black-box: none" gets no black-box test; its wiring is proven in-package
Source: p5-d6q.2 acceptance, "Black-box: none" (bd show p5-d6q.2); epic p5-d6q verification, "One black-box happy path and one unhappy path per epic boundary" and t18 "tested in a unit test with \"now\" passed in, not through a clock"

## p5-d6q: A Retry-After seconds value too large for a time.Duration counts as unparseable and gives no wait
Impact: a hostile or buggy server cannot make the wait negative, wrap round, or saturate at centuries
Rests on: no goal sentence, the recommendation only
Example: Retry-After "9223372037" gives RetryAfter 0, not -2562047h
Asked: on an overflowing Retry-After seconds value, treat it as unparseable (no wait) or saturate it?
Why: treat as unparseable, reviewer-security's first-named option; it matches the existing rule in retryAfter that an unparseable value gives no wait, while saturating would let a server hang a caller that follows the README
Source: no rule
