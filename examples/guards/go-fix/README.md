# go-fix

`go fix -diff` fails CI when Go's modernizers would rewrite the code, so
new code is written in the forms `go fix` writes (catalog build order
10, row a-go-fix in `docs/guards/go-catalog.md`; bead bs-1y3).

## Rule it enforces

- `languages/go.md`, heading "Tooling", rule **tool-guards** (the go fix
  guard, with the `atomictypes` analyzer left out because of
  **old-forms**).
- `languages/go.md`, heading "Go style", rule **modern-forms**.

`bad/` has one file per modernizer shown (any, rangeint, minmax,
slicescontains, waitgroupgo, stringscutprefix); `good/modern.go` holds
all six in the modern form.

## Protocol handoff

- **Rule ids:**
  - a-go-fix: `languages/go.md` tool-guards § Tooling; modern-forms § Go
    style.
- **Guard covers:**
  - a-go-fix: any rewrite `go fix`'s modernizers would make, minus
    `atomictypes`, in the files the build tags passed to it select.
- **Protocol keeps:**
  - a-go-fix: passing `-tags` for each build tag the project uses,
    since excluded files are skipped silently; modern forms no
    modernizer writes; typed atomics in new code, left to
    a-typed-atomics.

## Run

From this directory:

```sh
go fix -diff -atomictypes=false ./bad/...
go fix -diff -atomictypes=false ./good/...
```

In a project, CI runs `go fix -diff -atomictypes=false ./...`, adding
`-tags <tag>` once per build tag the project uses. `-diff` prints the
patch instead of applying it and exits non-zero when the patch is not
empty.

## Output on bad/

```text
$ go fix -diff -atomictypes=false ./bad/...
--- /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/any.go (old)
+++ /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/any.go (new)
@@ -4,4 +4,4 @@
 package bad
 
 // Keys takes interface{} where any is the modern spelling.
-func Keys(m map[string]interface{}) int { return len(m) }
+func Keys(m map[string]any) int { return len(m) }
--- /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/minmax.go (old)
+++ /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/minmax.go (new)
@@ -5,9 +5,6 @@
 
 // Larger picks the larger with if/else.
 func Larger(a, b int) int {
-	x := a
-	if b > a {
-		x = b
-	}
+	x := max(b, a)
 	return x
 }
--- /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/rangeint.go (old)
+++ /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/rangeint.go (new)
@@ -6,7 +6,7 @@
 // Total counts with a three-clause loop.
 func Total(n int) int {
 	s := 0
-	for i := 0; i < n; i++ {
+	for i := range n {
 		s += i
 	}
 	return s
--- /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/slicescontains.go (old)
+++ /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/slicescontains.go (new)
@@ -3,12 +3,9 @@
 
 package bad
 
+import "slices"
+
 // Has loops where slices.Contains says it.
 func Has(xs []string, x string) bool {
-	for _, v := range xs {
-		if v == x {
-			return true
-		}
-	}
-	return false
+	return slices.Contains(xs, x)
 }
--- /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/stringscutprefix.go (old)
+++ /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/stringscutprefix.go (new)
@@ -7,8 +7,8 @@
 
 // Path strips a prefix with HasPrefix and TrimPrefix.
 func Path(s string) string {
-	if strings.HasPrefix(s, "/api") {
-		return strings.TrimPrefix(s, "/api")
+	if after, ok := strings.CutPrefix(s, "/api"); ok {
+		return after
 	}
 	return s
 }
--- /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/waitgroupgo.go (old)
+++ /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/go-fix/bad/waitgroupgo.go (new)
@@ -8,10 +8,8 @@
 // Run starts f with Add/Done instead of wg.Go.
 func Run(f func()) {
 	var wg sync.WaitGroup
-	wg.Add(1)
-	go func() {
-		defer wg.Done()
+	wg.Go(func() {
 		f()
-	}()
+	})
 	wg.Wait()
 }
(exit status 1)
```

## Output on good/

```text
$ go fix -diff -atomictypes=false ./good/...

(exit status 0)
```

## Tried / didn't work

- `-atomictypes=false` works as a plain flag on `go fix` (analyzer flags
  pass through; `go tool fix help` lists the 26 analyzers). On a file
  with `var n int64` and `atomic.AddInt64(&n, 1)`, `-atomictypes=false`
  printed no diff; without it the diff rewrote the variable to
  `atomic.Int64` and the call to `n.Add(1)`. Typed atomics in new code
  are still wanted (catalog a-typed-atomics, a forbidigo rule on another
  branch); only the automatic rewrite of recorded old forms is off.
- A file behind `//go:build integration` with `interface{}` in it gave no
  diff and exit 0 until `-tags integration` was added: files excluded by
  build tags are silently skipped, so CI must pass each tag.
- The minmax fix rewrote `bad/minmax.go` to `x := max(b, a)`, argument
  order swapped; `good/` writes `max(a, b)`, which `go fix` also accepts.
- golangci-lint's `modernize` linter is the alternative host; bs-1y3
  settled on `go fix -diff` on the project's own toolchain, so it was
  not set up here.
