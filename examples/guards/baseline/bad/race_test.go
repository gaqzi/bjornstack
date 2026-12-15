// Rule: go test -race in CI. Catalog a-baseline (go.md tool-finish:61):
// this test passes without -race and fails with it.

package bad_test

import (
	"sync"
	"testing"
)

func TestUnguardedCounter(t *testing.T) {
	t.Parallel()
	n := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { n++ })
	}
	wg.Wait()
	if n == 0 {
		t.Fatal("no increments")
	}
}
