// Rule: go test -race in CI. Catalog a-baseline (go.md tool-finish:61).

package good_test

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestGuardedCounter(t *testing.T) {
	t.Parallel()
	var n atomic.Int64
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { n.Add(1) })
	}
	wg.Wait()
	if n.Load() != 2 {
		t.Fatalf("got %d increments, want 2", n.Load())
	}
}
