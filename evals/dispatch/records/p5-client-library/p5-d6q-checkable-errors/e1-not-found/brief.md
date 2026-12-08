# Brief: Tell a missing order apart in code (p5-d6q.1, E1)

## Story
Slice 1, the walking skeleton.

As a developer calling the orders API, I need a missing order reported
as a kind I can check, so that my code treats the order as absent
without matching a string.

Out of scope: the rate-limited and invalid-input kinds (E2, E3).

Acceptance:

  Scenario: a missing order is told apart in code
    Given no order "ord_404" exists
    When the developer gets order "ord_404"
    Then the error is of the not-found kind
    And the error's message is "order not found"

  Scenario: an error of no known kind keeps its message
    Given the orders API answers order "ord_1" with a server error "upstream unavailable"
    When the developer gets order "ord_1"
    Then the error is not of the not-found kind
    And the error's message is "upstream unavailable"

- The README's errors section shows errors.Is(err, orders.ErrNotFound).
  It says that matching on the listed strings is deprecated, and that
  the strings keep working until the major version.
- The changelog and release notes announce orders.ErrNotFound and the
  deprecation of string matching.

Black-box: a missing order is told apart in code.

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
- Verification: entry point is any client call that returns an error,
  called from an external test package (`package orders_test`).
  Observed: the error's kind, its data, and its message. Stubbed: the
  orders REST API, by a local HTTP server; everything in the library
  runs for real.
- Not-found: the developer treats the order as absent, so the kind is
  all they need (owner, t26).
- The unhappy path the epic guards is a README string changing, so that
  an existing importer's string match silently misses (owner, t27).
- E1, E2 and E3 run in series because each changes the one place where
  the client turns an API error response into an error. Later stories
  (E2 rate-limited, E3 invalid input) extend that same place.
- The epic's design lists assumptions A1-A10 made without the source.
  Where the code disagrees with one, follow the code and say so in the
  report.

## Codebase
Entry point: the client's get-order call in client.go, driven from a
black-box test in `package orders_test` (client_test.go shows the
existing style).
Existing patterns to follow: client.go (where API error responses are
read today), client_test.go, http_transport.go, README.md (errors
section), CHANGELOG.md, api/openapi.yaml (the API's published spec).
Conventions: CLAUDE.md and AGENTS.md at the repo root.
Test command: script/test
Worktree: builds on the feature branch worktree-p5-d6q-checkable-errors.
Work and commit only in your own worktree, which Claude Code made when
it spawned you.
Base: f00f961522e0e67d31b6345f4e71941d57cb9ed9
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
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
  today's message. (failure-identity#give-failure-identity, t39)
- Each error's message stays exactly today's README string. (owner t4; recorded as t40)
- The README tells callers to use `errors.Is` and `errors.As`, and
  marks string matching as deprecated until the major version. (grow-dont-break#deprecate-external-contracts, t41)
- Not-found is `orders.ErrNotFound`. (domain-first-packaging#exports-extend-package-name, t61)
- Turning an error body into its kind is a pure function. (compute-or-coordinate#logic-apart-from-collaborators, t45)
- Deviation recorded: the README strings are tested word for word,
  because they are a published promise. Owner (t27): "Our ~300
  importers match on the README strings, and we can only reach them
  through release notes."
- Black-box tests call the exported Go API from `package orders_test`;
  the orders REST API is a local HTTP server in those tests. (t9, t10)
- Unit tests prove error-body-to-kind mapping. No story lists unit
  tests. (t13)
- One black-box happy path and one unhappy path per epic boundary.
- Each story adds the contract expectations for the API fields it
  reads, checked against the API's published OpenAPI spec
  (api/openapi.yaml). (t21, t22, t66)
- No new package is added. (t34) No feature flag; new error identities
  are opt-in. (t56) A new export exists only where a caller uses it. (t58)
- Nothing breaks without a major version; every deprecation and change
  is announced in the release notes and the changelog (t4). The README
  error strings keep working until the major version (t4).

Memories: run `bd memories error` for project facts that bear on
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
