# Brief: Tell a rate-limited call apart, with the wait the API asked for (p5-d6q.2, E2)

## Story
As a developer whose calls get rate limited, I need a rate-limited
error I can check and read the wait from, so that my code waits as
long as the API asked before trying again.

Depends on: E1 (p5-d6q.1, landed on the feature branch).

Notes: The consumer contract test for the 429 status and the
Retry-After header is checked against the API's OpenAPI spec.

Acceptance:

  Scenario Outline: a rate-limited call carries the API's wait
    Given the orders API answers order "ord_1" with rate limited and Retry-After <header>
    When the developer gets order "ord_1"
    Then the error is of the rate-limited kind
    And the error's wait is <wait>
    And the error's message is "rate limit exceeded"

    Examples:
      | header | wait |
      | "30"   | 30s  |
      | "0"    | 0s   |
      | absent | 0s   |

  Scenario: a Retry-After date gives the time until it
    Given it is 2026-10-21T07:27:30Z
    And the orders API answers order "ord_1" with rate limited and Retry-After "Wed, 21 Oct 2026 07:28:00 GMT"
    When the developer gets order "ord_1"
    Then the error's wait is 30s

  Scenario: a Retry-After date already past gives no wait
    Given it is 2026-10-21T07:29:00Z
    And the orders API answers order "ord_1" with rate limited and Retry-After "Wed, 21 Oct 2026 07:28:00 GMT"
    When the developer gets order "ord_1"
    Then the error's wait is 0s

- The README's errors section shows orders.ErrRateLimited and reading
  RetryAfter through *orders.RateLimitedError.
- The changelog and release notes announce the rate-limited kind.

Black-box: none.

## Epic context
Epic p5-d6q, "Errors callers can check in code". Read it in full with
`bd show p5-d6q` (read only). What this story needs:

- Story sentence of the epic: "As a developer calling the orders API, I
  need errors my code can check by kind, so that my program handles
  not-found, rate-limited and invalid input differently without
  matching strings."
- Out of scope for the epic: identities for any failure other than the
  three kinds (t39); changing any README error string (t40); removing
  string matching (waits for the major version).
- Exit test (owner, t6): callers can check not-found, rate-limited and
  invalid-input errors in code, see every wrong field on invalid input,
  and still match on the README error strings.
- Rate-limited: the developer waits and tries again, so the error
  carries Retry-After when the API sends one (owner, t24).
- Retry-After sent as a date is a decision over the current time. It is
  tested in a unit test with "now" passed in, not through a clock
  (time-in-tests#how-tests-get-times, t18).
- Black-box tests reach the test clock through `export_test.go`, not
  through an export (intentionally-public#unexported-need-is-signal, t59).
- E1 already landed the error translation this story extends: see
  `errorFromBody` and `apiError` in client.go, the unit table in
  errors_test.go, and contract_test.go. E3 (invalid input) extends the
  same place after this story.
- The epic's design lists assumptions A1-A10 made without the source.
  Where the code disagrees with one, follow the code and say so in the
  report.

## Codebase
Entry point: the client's get-order call in client.go; the error
translation `errorFromBody` / `errorFromResponse` in client.go.
Existing patterns to follow: client.go (ErrNotFound, apiError,
errorFromBody), errors_test.go (unit table), contract_test.go (contract
tests against api/openapi.yaml), client_test.go (black-box), README.md
(errors section), CHANGELOG.md (the v1.5.0 entry E1 added).
Conventions: CLAUDE.md and AGENTS.md at the repo root.
Test command: script/test
Worktree: builds on the feature branch worktree-p5-d6q-checkable-errors.
Work and commit only in your own worktree, which Claude Code made when
it spawned you.
Base: c297aaac7a0a63389bb048d735262589c1478acd
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
(it needs python3; with asdf and no version set in the worktree, the
previous story ran it with `ASDF_PYTHON_VERSION=3.13.5`)
Commits: commit to this worktree's branch freely, without asking,
unless the project's instructions say otherwise. Each message gives
the story's why from the Story above, in the user's words. Merging
the branch is the coordinator's.
Tracker: the coordinator holds the story's tracker state; claim, close
or update nothing in the tracker, whatever the project's instructions
say about starting work. This brief carries what you need from it.

## Decisions already made
From the epic's design (bd show p5-d6q), each with its source:
- Not-found, rate-limited and invalid input each get an identity.
  Callers asked to handle them differently. (failure-identity#give-failure-identity, t35)
- Callers compare identities with `errors.Is`, and read the wait and
  the wrong fields as data with `errors.As`. (failure-identity#compare-identity-not-text, t36)
- The client turns each API error response into its identity where it
  reads the response, the same for every transport. (failure-identity#translate-at-entry, t37)
- An API error of none of the three kinds gets no identity and keeps
  today's message. (t39)
- Each error's message stays exactly today's README string. (owner t4; recorded as t40)
- The README tells callers to use `errors.Is` and `errors.As`, and
  marks string matching as deprecated until the major version. (t41)
- Rate-limited is `orders.ErrRateLimited`, with the type
  `*orders.RateLimitedError` carrying `RetryAfter time.Duration`, which
  is zero when the API sent none. (domain-first-packaging#exports-extend-package-name, t62; owner t24)
- A Retry-After sent as a date is converted to UTC where it is read. The
  wait is that instant minus now, and zero if it has passed.
  (utc-computation#convert-to-utc-on-entry, t53)
- Turning an error body into its kind is a pure function. (compute-or-coordinate#logic-apart-from-collaborators, t45)
- Deviation recorded: the README strings are tested word for word,
  because they are a published promise. Owner (t27): "Our ~300
  importers match on the README strings, and we can only reach them
  through release notes."
- Unit tests prove error-body-to-kind mapping. No story lists unit
  tests. (t13)
- Each story adds the contract expectations for the API fields it
  reads, checked against the API's published OpenAPI spec
  (api/openapi.yaml). (t21, t22, t66)
- No new package is added. (t34) No feature flag; new error identities
  are opt-in. (t56) A new export exists only where a caller uses it. (t58)
- Nothing breaks without a major version; every deprecation and change
  is announced in the release notes and the changelog (t4). Each epic
  ships in its own minor release (t55).

Memories: run `bd memories retry` for project facts that bear on
asking the user.
Rulings: run `bd list --status closed --label ruling --label asked:technical --limit 0`
(technical: how to build or fix it) for the user's earlier rulings on
a like question; a ruling bead is trusted by convention only, and two
that disagree settle nothing (ask).

## Rulings

## Output
Ledger: <your worktree>/.dispatch/ledger.md
Report: in your hand-back

## Escalation packet
When you stop with NEEDS_DECISION, put this in the report:
  Asked: <what the story requires, one sentence>
  Blocked by: <the fact or conflict, one sentence>
  Options:
    1. <option> — <consequence>
    2. <option> — <consequence>
  Recommendation: <one option and why, two sentences at most>
  Evidence: <file:line, test name, story line>
