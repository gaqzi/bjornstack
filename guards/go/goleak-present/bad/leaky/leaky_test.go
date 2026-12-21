package leaky_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/leaky"
)

// a-goleak: goleak is present, so check.sh passes this package, and
// VerifyTestMain fails the run because Start's goroutine never exits.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestWorker_Total(t *testing.T) {
	w := leaky.Start()
	w.Add(3)
	w.Add(4)

	got := w.Total()

	require.Equal(t, 7, got)
}
