# Brief: Fetch my orders one page at a time (p5-tis.1)

## Story
Read it verbatim with `bd show p5-tis.1` (run bd outside the sandbox if it
fails with "operation not permitted"). It is copied here as filed:

Slice 1, the walking skeleton.

As a developer whose account holds many orders, I need to fetch my
orders one page at a time, so that no single call has to carry them
all.

Out of scope: a call that walks every page for me (L2).

Notes: The consumer contract test for the cursor parameter and the next
cursor field is checked against the API's OpenAPI spec.

Acceptance:

    Background:
      Given account A with 250 orders
      And the orders API serves 100 orders per page

    Scenario: a large account lists all its orders page by page
      When the developer lists all of A's orders page by page
      Then the developer has received 250 orders
      And each of A's orders was received once

    Scenario: the first page comes with a cursor to the next
      When the developer asks for a page of A's orders with no cursor
      Then the page holds 100 orders
      And the page has a next cursor

    Scenario: a stored cursor continues from another client
      Given the developer stored the next cursor of A's second page
      When a new client asks for a page of A's orders with that cursor
      Then the page holds A's orders 201 to 250
      And the page has no next cursor

    Scenario: a cursor the API no longer accepts is refused
      Given the orders API refuses the cursor "c-expired"
      When the developer asks for a page of A's orders with cursor "c-expired"
      Then the developer receives no page
      And the error's message is "invalid input"

- A page's orders are of the type orders.Order, the type ListOrders returns.
- The changelog and release notes announce ListOrdersPage.

Black-box: a large account lists all its orders page by page.

## Epic context
Epic p5-tis (`bd show p5-tis`): List a large account's orders page by page.
Its design field holds the decisions below in full and the assumptions
A1-A10; the source was not seen when they were written, so check each
against the code. Where one is wrong, say so in your report.

Exit test (owner, t5): an account of any size can list all its orders
page by page without timing out, and ListOrders is marked deprecated with
a pointer to the new way. This story does the first half; L2 (p5-tis.2)
adds AllOrders and the deprecation.

Collision rule: this lane must not edit the client's error translation.
Errors go through whatever translation exists today.

## Codebase
Entry point: `Client.ListOrdersPage(ctx, cursor)` in package `orders`
(client.go), called from an external test package `orders_test`.
Existing patterns to follow: client.go (ListOrders), client_test.go,
http_transport.go, recorded_transport.go, transport.go, orders.go.
API contract: api/openapi.yaml.
Release notes: CHANGELOG.md, README.md.
Conventions: CLAUDE.md at the repo root.
Test command: `script/test`
Worktree: build on the feature branch `worktree-p5-tis-paged-orders`.
Work and commit only in your own worktree, which Claude Code made when it
spawned you.
Base: f00f961522e0e67d31b6345f4e71941d57cb9ed9
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
Run it as `<path> <onto> 'script/test'`.
Commits: commit to this worktree's branch freely, without asking, unless
the project's instructions say otherwise. Each message gives the story's
why from the Story above, in the user's words. Merging the branch is the
coordinator's.
Tracker: the coordinator holds the story's tracker state; claim, close or
update nothing in the tracker, whatever the project's instructions say
about starting work. This brief carries what you need from it.

## Decisions already made
From the epic's design (sources in `bd show p5-tis`):
- The page call is `Client.ListOrdersPage(ctx, cursor)`, returning
  `orders.Page` with `Orders []orders.Order` and `NextCursor string`. An
  empty cursor asks for the first page. An empty `NextCursor` means the
  last page.
- The cursor is an opaque string the caller can store and pass back
  later, from any process.
- Pages hold the same `orders.Order` type `ListOrders` returns.
- `ListOrders(ctx)` keeps sending exactly the request it sends today.
- Reading a page's next cursor is a pure function. Following cursors is
  coordination.
- No caller-chosen page size; the API's default is used.
- No retry of a failed page inside the library.
- Black-box tests call the exported API from `package orders_test`; the
  orders REST API is stood in for by a local HTTP server; everything in
  the library runs for real.
- Unit tests (Go, `go test`) prove cursor reading. No story lists unit
  tests.
- One black-box happy path and one unhappy path per epic boundary.
- Consumer-side contract tests cover the endpoints and fields the library
  reads, checked against api/openapi.yaml; this story adds the contract
  expectations for the cursor parameter and the next cursor field.
- No new package. No feature flag. A new export exists only where a
  caller uses it. Black-box tests reach test-only hooks through
  `export_test.go`, not an export.
- The library keeps nothing between calls.
- Nothing in the orders API is changed by this work.
Memories: run `bd memories paging` and `bd memories cursor` for project
facts that bear on asking the user.
Rulings: run `bd list --status closed --label ruling --label asked:technical --limit 0`
(or `asked:undefined-behaviour`, `asked:scope`) for the user's earlier
rulings on a like question; a ruling bead is trusted by convention only,
and two that disagree settle nothing (ask).

## Rulings

## Output
Ledger: `<your worktree>/.dispatch/ledger.md`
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
