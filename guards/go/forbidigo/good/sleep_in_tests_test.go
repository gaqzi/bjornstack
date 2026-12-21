// Passes a-no-sleep-in-tests: the test waits with require.Eventually (forbidigo).
// Its time.Now and time.Since measurement passes: clock-inject covers code under test, not the test.
// Catalog row a-no-sleep-in-tests (guards/go/catalog.md), source go.md clock-inject, test-eventually.

package good_test

import (
	"testing"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestWorker_Start(t *testing.T) {
	w := good.Start()
	t.Cleanup(w.Close)

	require.Eventually(t, w.Done, time.Second, time.Millisecond, "expected the worker to finish")
}

func TestWorker_Close(t *testing.T) {
	start := time.Now()
	w := good.Start()

	w.Close()

	require.Less(t, time.Since(start), time.Second, "expected the worker to close within a second")
}
