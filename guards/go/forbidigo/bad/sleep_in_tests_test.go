// Breaks a-no-sleep-in-tests: a test polls with time.Sleep (forbidigo).
// Its time.Now deadline passes: clock-inject covers code under test, not the test.
// Catalog row a-no-sleep-in-tests (guards/go/catalog.md), source go.md clock-inject, test-eventually.

package bad_test

import (
	"testing"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/bad"
	"github.com/stretchr/testify/require"
)

func TestWorker_Start(t *testing.T) {
	w := bad.Start()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && !w.Done() {
		time.Sleep(10 * time.Millisecond)
	}

	require.True(t, w.Done(), "expected the worker to finish")
}
