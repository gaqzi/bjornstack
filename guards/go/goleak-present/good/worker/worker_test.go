package worker_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/gaqzi/bjornstack/guards/go/goleak-present/good/worker"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestWorker_Total(t *testing.T) {
	w := worker.Start()
	t.Cleanup(w.Close)
	w.Add(3)
	w.Add(4)

	got := w.Total()

	require.Equal(t, 7, got)
}
