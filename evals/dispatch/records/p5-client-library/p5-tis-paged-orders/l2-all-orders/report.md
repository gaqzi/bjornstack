# Report: List every order of a large account in one call (p5-tis.2), fix round 1

Status: DONE

## Built
Fix round 1 is done: all four findings are addressed and the round left no fixup commit. Test-only edits went through the test-writer; no production code changed. `script/test` passed, and the per-commit run onto c614d79409b0599e346720adbd22d58ef5abd4da exited 0. The per-commit run's tests came from cache, but the test-writer ran `script/test` unsandboxed before the commit and it passed.

Worktree: /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/agent-a354484f7834826c5
Branch: worktree-agent-a354484f7834826c5
Head: c0874acef6d3ee205bac9fd81c79bc500c03ee9d

Findings:
1. Recording replay test (all_orders_test.go): the recorded body now carries `"next_cursor":"c-100"`, so a paging ListOrders would send a second request and fail. The test-writer ran a temporary mutation that made ListOrders follow cursors. The test then failed with `no recording for GET /orders?cursor=c-100`. The mutation was reverted, and `git diff` of client.go was empty afterwards. The comment is corrected.
2. Stop-after-ten test: it now collects the ten `Order()` values and the request log into one struct and compares them once with `accountA()[:10]` and `[]string{""}`.
3. Stub error code (paged_orders_test.go): the failing page now answers code `internal`, which is in the spec's enum. The message "server error" is the stub's own. Comments in the stub and in the second-page test say so, and the test still asserts that text.
4. A1-A10 checked against the code (read-only; no code changed for any of them):
- A1 holds. `orders.Transport` has one method, `Send(ctx, *Request) (*Response, error)` (transport.go:28-30).
- A2 holds for the code before L1. `ListOrders` was the only list method; `ListOrdersPage` (client.go:48) is L1's addition.
- A3 holds on the API side. api/openapi.yaml:14-18 has the `cursor` query parameter, and :119-129 has OrderPage with `next_cursor` required and empty on the last page. `ListOrders` ignores `next_cursor` (client.go:28-36), which is why a recording of a big account is multi-page.
- A4 holds. The spec's Error has `code`, `message` and `fields` (openapi.yaml:130-150). `errorFromResponse` passes only the message on as a plain string.
- A5 holds. recorded_transport.go:33-35 names the file after method and path, query included. `Send` at :80-91 matches on exactly that, so a cursor request needs its own recording.
- A6 is only half checkable. README.md:79-82 states semantic versioning. go.mod has no major-version suffix and there are no git tags. "The planned major is the next major" has no source in the repo.
- A7 holds. The package is `orders` (orders.go:1-2) and the type is `Client` (client.go:13).
- A8 holds. Both transports live in package `orders`. http_transport.go:10-11 documents HTTPTransport as safe for concurrent use, and the recorded transport (recorded_transport.go:67-68) is documented the same way and keeps no state.
- A9 holds on the README side. README.md:60-64 lists "order not found", "rate limit exceeded" and "invalid input". The code passes any API message through, so the list is a documentation promise, not an enforced set.
- A10 cannot be confirmed from the code. The spec lists a 400 InvalidInput for GET /orders (openapi.yaml:28-29), and Error.`fields` exists, but nothing names a `cursor` field. The test stub's "c-expired" case encodes the assumption and only that.
- Also noted: the spec lists no 500 for GET /orders (openapi.yaml:21-31), although the Error code enum has `internal` (:136). The second-page test relies on a 500 the spec does not describe.

## Commits
- c0874ac Add Client.AllOrders and deprecate ListOrders (behavioural; fixup squashed, tree identical before and after)

## Assumed, unchecked, cut
- Assumed: the hand-written recording matches the format the current release's `NewRecordingTransport` writes, from reading recorded_transport.go, not from a real recording made with a tagged release.
- Unchecked: the earlier "no test file changed by green" guard. The files were untracked at the time, so there was no baseline to diff.
- Unchecked: A6's "next major" and A10's cursor-field behaviour. Neither is in the repo.
- Cut: none
