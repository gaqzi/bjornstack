// Package flagtest runs one test body with a flag off and on.
package flagtest

import (
	"context"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flags"
)

// Case is one flagged change: Act runs the code under test, Off
// asserts nothing changed, On asserts the new behaviour.
type Case[T any] struct {
	Act func(ctx context.Context) T
	Off func(t *testing.T, got T)
	On  func(t *testing.T, got T)
}

// OffOn runs c.Act with f off, then on, each with its own assertion.
func OffOn[T any](t *testing.T, f flags.Flag, c Case[T]) {
	t.Helper()
	t.Run("off", func(t *testing.T) {
		c.Off(t, c.Act(context.Background()))
	})
	t.Run("on", func(t *testing.T) {
		c.On(t, c.Act(flags.With(context.Background(), f)))
	})
}
