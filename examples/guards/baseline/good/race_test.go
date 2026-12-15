// Rule: go test -race in CI. Catalog a-baseline (go.md tool-finish:61).

package good_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardedCounter(t *testing.T) {
	t.Parallel()
	var n atomic.Int64
	var wg sync.WaitGroup
	wg.Go(func() { n.Add(1) })
	wg.Go(func() { n.Add(1) })
	wg.Wait()
	require.Equal(t, int64(2), n.Load(), "expected both goroutines to increment")
}
