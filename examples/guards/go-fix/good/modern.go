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
