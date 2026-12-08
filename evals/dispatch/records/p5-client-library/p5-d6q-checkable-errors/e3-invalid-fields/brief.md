# Brief: See every wrong field of an invalid request (p5-d6q.3, E3)

## Story
As a developer submitting orders, I need every wrong field of an
invalid request, so that I can show each message beside the field it
belongs to.

Depends on: E2 (p5-d6q.2, landed on the feature branch).

Notes: The consumer contract test for the field list in the API's error
body is checked against the API's OpenAPI spec.

Acceptance:

  Scenario: an invalid request keeps its README message
    When the developer creates an order with quantity 0 and no customer
    Then the error is of the invalid-input kind
    And the error's message is "invalid input"

  Scenario: every wrong field is listed as the API spells it
    Given the orders API refuses a create-order request with field "quantity" "must be at least 1" and field "customer" "is required"
    When the developer creates an order with quantity 0 and no customer
    Then the error's fields hold "quantity" with "must be at least 1"
    And the error's fields hold "customer" with "is required"
    And the error's fields hold nothing else

  Scenario: a nested field keeps the API's spelling
    Given the orders API refuses a create-order request with field "shipping_address.postcode" "is not a valid postcode"
    When the developer creates an order with shipping postcode "x"
    Then the error's fields hold "shipping_address.postcode" with "is not a valid postcode"

- The README's errors section shows orders.ErrInvalidInput and
  reading Fields through *orders.InvalidInputError.
- The changelog and release notes announce the invalid-input kind and
  its field list.

Black-box: an invalid request keeps its README message.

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
- Each wrong field: the developer shows its message beside their own
  form field, so each entry carries the field name as the API spells it
  and the API's message (owner, t25).
- The epic's unhappy path is a README string changing, so that an
  existing importer's string match silently misses (owner, t27). This
  story's black-box scenario guards the "invalid input" string.
- E1 and E2 already landed the error translation this story extends:
  `ErrNotFound`, `ErrRateLimited`, `RateLimitedError`, `apiError` and the
  pure `errorFromBody(status, header, body, now)` in client.go; the unit
  table in errors_test.go; contract_test.go; client_internal_test.go.
- Black-box tests use `package orders_test`, with the orders API as a
  local HTTP server (client_test.go). The black-box budget is one happy
  and one unhappy path per epic boundary: this story adds exactly the
  one black-box scenario its acceptance names, and the other scenarios
  are proven below the black box.
- The epic's design lists assumptions A1-A10 made without the source.
  A4 says an API error response for invalid input carries a list of
  fields, each with a message. Where the code or api/openapi.yaml
  disagrees with one, follow them and say so in the report.

## Codebase
Entry point: the client's create-order call in client.go; the error
translation `errorFromBody` / `errorFromResponse` in client.go.
Existing patterns to follow: client.go (ErrNotFound, ErrRateLimited,
RateLimitedError, apiError, errorFromBody), errors_test.go (unit table),
contract_test.go (contract tests against api/openapi.yaml),
client_test.go (black-box), README.md (errors section), CHANGELOG.md
(the v1.5.0 entry).
Conventions: CLAUDE.md and AGENTS.md at the repo root.
Test command: script/test
Worktree: builds on the feature branch worktree-p5-d6q-checkable-errors.
Work and commit only in your own worktree, which Claude Code made when
it spawned you.
Base: 51b715d3cc4b2f7e4924d9e75db60c2b93b412c1
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
(it needs python3; with asdf and no version set in the worktree, earlier
stories ran it with `ASDF_PYTHON_VERSION=3.13.5`. `script/test` may be
refused `.gocache/` in the sandbox; earlier stories ran `go vet` and
`go test ./...` with `GOCACHE=$TMPDIR/gocache GOTOOLCHAIN=local`)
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
- An invalid request is one failure that lists every wrong field.
  (failure-identity#split-by-what-caller-acts-on, t38)
- An API error of none of the three kinds gets no identity and keeps
  today's message. (t39)
- Each error's message stays exactly today's README string. (owner t4; recorded as t40)
- The README tells callers to use `errors.Is` and `errors.As`, and
  marks string matching as deprecated until the major version. (t41)
- Invalid input is `orders.ErrInvalidInput`, with the type
  `*orders.InvalidInputError` whose `Fields` holds
  `orders.FieldError{Field, Message}`. (domain-first-packaging#exports-extend-package-name, t63; owner t25)
- Turning an error body into its kind is a pure function. (compute-or-coordinate#logic-apart-from-collaborators, t45)
- Deviation recorded: the README strings are tested word for word,
  because they are a published promise. Owner (t27): "Our ~300
  importers match on the README strings, and we can only reach them
  through release notes."
- Unit tests prove error-body-to-kind mapping and wrong-field parsing.
  No story lists unit tests. (t13)
- One black-box happy path and one unhappy path per epic boundary.
- Each story adds the contract expectations for the API fields it
  reads, checked against the API's published OpenAPI spec
  (api/openapi.yaml). (t21, t22, t66)
- No new package is added. (t34) No feature flag; new error identities
  are opt-in. (t56) A new export exists only where a caller uses it. (t58)
- Nothing breaks without a major version; every deprecation and change
  is announced in the release notes and the changelog (t4). Each epic
  ships in its own minor release (t55).

Memories: run `bd memories invalid` for project facts that bear on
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
