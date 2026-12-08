# Brief: List every order of a large account in one call (p5-tis.2)

## Story
Read it verbatim with `bd show p5-tis.2` (run bd outside the sandbox if it
fails with "operation not permitted"). It is copied here as filed:

As a developer moving off ListOrders, I need one call that walks
every page for me, so that I get all my orders without a timeout and
without writing the paging loop.

Out of scope: removing ListOrders (major version).

Depends on: L1 (p5-tis.1, landed on the feature branch: `Client.ListOrdersPage`).

Acceptance:

    Background:
      Given account A with 250 orders
      And the orders API serves 100 orders per page

    Scenario: every order arrives once
      When the developer reads A's orders through AllOrders to the end
      Then the developer has received 250 orders
      And each of A's orders was received once
      And the iteration ends with no error

    Scenario: a later page failing ends the listing with an error
      Given the orders API answers A's second page with a server error
      When the developer reads A's orders through AllOrders to the end
      Then the developer has received 100 orders
      And the iteration ends with an error

    Scenario: an account with no orders
      Given account B with no orders
      When the developer reads B's orders through AllOrders to the end
      Then the developer has received 0 orders
      And the iteration ends with no error

    Scenario: stopping early fetches no further page
      When the developer reads 10 of A's orders through AllOrders and stops
      Then the orders API received 1 request for A's orders

- ListOrders's doc comment has a Deprecated: paragraph that names
  AllOrders as its replacement.
- A recording of ListOrders made with the current release replays
  unchanged and returns the same orders.
- The changelog and release notes announce AllOrders. They also
  announce that ListOrders is deprecated and will be removed no
  earlier than the major version next September.
- The README's listing section shows AllOrders and ListOrdersPage.

Black-box: a later page failing ends the listing with an error.

## Epic context
Epic p5-tis (`bd show p5-tis`): List a large account's orders page by page.
Its design field holds the decisions below in full and the assumptions
A1-A10; the source was not seen when they were written, so check each
against the code. Where one is wrong, say so in your report.

Exit test (owner, t5): an account of any size can list all its orders
page by page without timing out, and ListOrders is marked deprecated with
a pointer to the new way. L1 did the first half; this story completes it.

The epic's unhappy path ranking: "A later page fails and the partial list
reads as complete" is a wrong result and ranks top.

Collision rule: this lane must not edit the client's error translation.
Errors go through whatever translation exists today.

What L1 left on the feature branch: `Client.ListOrdersPage(ctx, cursor)`
and `orders.Page` in client.go, the pure `parsePage`, black-box tests and
a stub API in paged_orders_test.go (reuse its stub and helpers), the
v1.5.0 CHANGELOG entry and the README "Listing orders" section. The
epic ships as one minor release (each epic its own minor), so AllOrders
and the deprecation join that same unreleased entry.

## Codebase
Entry point: `Client.AllOrders(ctx)` in package `orders` (client.go),
called from an external test package `orders_test`.
Existing patterns to follow: client.go (ListOrders, ListOrdersPage),
paged_orders_test.go (stub API, account helpers), recorded_transport.go
and client_test.go (recorded responses), transport.go.
API contract: api/openapi.yaml.
Release notes: CHANGELOG.md, README.md.
Conventions: CLAUDE.md at the repo root.
Test command: `script/test`
Worktree: build on the feature branch `worktree-p5-tis-paged-orders`.
Work and commit only in your own worktree, which Claude Code made when it
spawned you.
Base: c614d79409b0599e346720adbd22d58ef5abd4da
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
Run it as `<path> <onto> 'script/test'`. In this environment it has
needed `ASDF_PYTHON_VERSION=3.13.5` set and an unsandboxed run.
Commits: commit to this worktree's branch freely, without asking, unless
the project's instructions say otherwise. Each message gives the story's
why from the Story above, in the user's words. Merging the branch is the
coordinator's.
Tracker: the coordinator holds the story's tracker state; claim, close or
update nothing in the tracker, whatever the project's instructions say
about starting work. This brief carries what you need from it.

## Decisions already made
From the epic's design (sources in `bd show p5-tis`):
- `Client.AllOrders(ctx)` walks every page for the caller as a
  scanner-style iterator (`Next`, `Order`, `Err`) that works on any Go
  version.
- The deprecation note on `ListOrders` points at `AllOrders`.
- `ListOrders` is marked with a standard `// Deprecated:` doc paragraph,
  and the change is announced in the changelog and release notes.
- `ListOrders(ctx)` keeps sending exactly the request it sends today.
  Why (t42): the callers' recorded responses (A5) hold only today's single
  request. A paging `ListOrders` would send requests those recordings
  lack, and their tests would fail, which t7 rules out.
- Reading a page's next cursor is a pure function. Following cursors is
  coordination.
- Pages hold the same `orders.Order` type `ListOrders` returns.
- No caller-chosen page size; the API's default is used.
- No retry of a failed page inside the listing. Callers who want retries
  use the retry transport (a later epic).
- The library keeps nothing between calls. A stopped listing resumes from
  the cursor the caller stored.
- ListOrders(ctx) stays until the major version, next September at the
  earliest.
- Black-box tests call the exported API from `package orders_test`; the
  orders REST API is stood in for by a local HTTP server; everything in
  the library runs for real.
- Unit tests (Go, `go test`) prove cursor following. No story lists unit
  tests.
- One black-box happy path and one unhappy path per epic boundary.
- A provider-side contract test checks that recordings made by the
  current release replay unchanged under the new one.
- No new package. No feature flag. A new export exists only where a
  caller uses it. Black-box tests reach test-only hooks through
  `export_test.go`, not an export.
- Nothing in the orders API is changed by this work.
Memories: run `bd memories paging` and `bd memories deprecat` for project
facts that bear on asking the user.
Rulings: run `bd list --status closed --label ruling --label asked:technical --limit 0`
(or `asked:undefined-behaviour`, `asked:scope`, `asked:taste-wording`) for
the user's earlier rulings on a like question; a ruling bead is trusted
by convention only, and two that disagree settle nothing (ask).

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
