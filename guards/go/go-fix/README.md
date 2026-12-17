# go-fix

Kind: script
Status: works
Summary: `go fix -diff` is empty: code is in the forms go fix writes

`go fix -diff` fails CI when Go's modernizers would rewrite the code, so
new code is written in the forms `go fix` writes (catalog build order
10, row a-go-fix in `guards/go/catalog.md`; bead bs-1y3).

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

<!-- generated:run -->
## Run

Catalog rows: [a-go-fix](../catalog.md#a-installable-today)

```sh
$ go fix -diff -atomictypes=false ./bad/...
$ go fix -diff -atomictypes=false ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ go fix -diff -atomictypes=false ./bad/...
--- ./bad/any.go (old)
+++ ./bad/any.go (new)
@@ -4,4 +4,4 @@
 package bad
 
 // Keys takes interface{} where any is the modern spelling.
-func Keys(m map[string]interface{}) int { return len(m) }
+func Keys(m map[string]any) int { return len(m) }
--- ./bad/minmax.go (old)
+++ ./bad/minmax.go (new)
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
--- ./bad/rangeint.go (old)
+++ ./bad/rangeint.go (new)
@@ -6,7 +6,7 @@
 // Total counts with a three-clause loop.
 func Total(n int) int {
 	s := 0
-	for i := 0; i < n; i++ {
+	for i := range n {
 		s += i
 	}
 	return s
--- ./bad/slicescontains.go (old)
+++ ./bad/slicescontains.go (new)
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
--- ./bad/stringscutprefix.go (old)
+++ ./bad/stringscutprefix.go (new)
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
--- ./bad/waitgroupgo.go (old)
+++ ./bad/waitgroupgo.go (new)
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
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go fix -diff -atomictypes=false ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/any.go

```go
// Rule: go fix modernizer "any". Catalog a-go-fix (go.md tool-guards:78,
// modern-forms:1307).

package bad

// Keys takes interface{} where any is the modern spelling.
func Keys(m map[string]interface{}) int { return len(m) }
```

### bad/minmax.go

```go
// Rule: go fix modernizer "minmax". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

// Larger picks the larger with if/else.
func Larger(a, b int) int {
	x := a
	if b > a {
		x = b
	}
	return x
}
```

### bad/rangeint.go

```go
// Rule: go fix modernizer "rangeint". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

// Total counts with a three-clause loop.
func Total(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += i
	}
	return s
}
```

### bad/slicescontains.go

```go
// Rule: go fix modernizer "slicescontains". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

// Has loops where slices.Contains says it.
func Has(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
```

### bad/stringscutprefix.go

```go
// Rule: go fix modernizer "stringscutprefix". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

import "strings"

// Path strips a prefix with HasPrefix and TrimPrefix.
func Path(s string) string {
	if strings.HasPrefix(s, "/api") {
		return strings.TrimPrefix(s, "/api")
	}
	return s
}
```

### bad/waitgroupgo.go

```go
// Rule: go fix modernizer "waitgroupgo". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

import "sync"

// Run starts f with Add/Done instead of wg.Go.
func Run(f func()) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		f()
	}()
	wg.Wait()
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/modern.go

```go
// Rule: go fix modernizers (any, rangeint, minmax, slicescontains,
// waitgroupgo, stringscutprefix). Catalog a-go-fix (go.md
// tool-guards:78, modern-forms:1307): the forms go fix writes.

// Package good holds each modernizer's form, as go fix writes it.
package good

import (
	"slices"
	"strings"
	"sync"
)

// Keys takes any.
func Keys(m map[string]any) int { return len(m) }

// Total ranges over an integer.
func Total(n int) int {
	s := 0
	for i := range n {
		s += i
	}
	return s
}

// Larger uses max.
func Larger(a, b int) int { return max(a, b) }

// Has uses slices.Contains.
func Has(xs []string, x string) bool { return slices.Contains(xs, x) }

// Run starts f with wg.Go.
func Run(f func()) {
	var wg sync.WaitGroup
	wg.Go(f)
	wg.Wait()
}

// Path strips a prefix with CutPrefix.
func Path(s string) string {
	if after, ok := strings.CutPrefix(s, "/api"); ok {
		return after
	}
	return s
}
```
<!-- /generated:code-good -->

## Run notes

In a project, CI runs `go fix -diff -atomictypes=false ./...`, adding
`-tags <tag>` once per build tag the project uses. `-diff` prints the
patch instead of applying it and exits non-zero when the patch is not
empty.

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
