package worker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/worker"
)

// b-goleak-present: no goleak.VerifyTestMain or goleak.VerifyNone in
// this package's tests, so the goroutine Start leaks goes unseen.
func TestWorker_Total(t *testing.T) {
	w := worker.Start()
	w.Add(3)
	w.Add(4)

	got := w.Total()

	require.Equal(t, 7, got)
}
