// Breaks a-no-sleep-in-tests: a test waits with time.Sleep (forbidigo).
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

	time.Sleep(50 * time.Millisecond)

	require.True(t, w.Done(), "expected the worker to finish")
}
