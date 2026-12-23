package good_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/gaqzi/bjornstack/guards/go/conv-goroutine-groups/good"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestDrainer_Close(t *testing.T) {
	d := good.NewDrainer(t.Context())

	d.Close()
}

var errFetch = errors.New("fetch failed")

func TestFetchAll(t *testing.T) {
	fetches := []func(context.Context) error{
		func(context.Context) error { return errFetch },
		func(ctx context.Context) error { <-ctx.Done(); return nil },
	}

	err := good.FetchAll(t.Context(), fetches)

	require.ErrorIs(t, err, errFetch, "expected the first fetch's error, with the second cancelled")
}

func TestRunAll(t *testing.T) {
	t.Run("returns once tasks that need each other have finished", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			met := make(chan struct{})
			var finished atomic.Int32
			tasks := []func(){
				func() { <-met; <-time.After(time.Second); finished.Add(1) },
				func() { close(met); <-time.After(time.Second); finished.Add(1) },
			}

			good.RunAll(tasks)

			require.Equal(t, int32(2), finished.Load(), "expected RunAll to return after both tasks finished")
		})
	})
}
