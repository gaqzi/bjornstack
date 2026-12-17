// Package edge talks to an outside system.
//
//bs:edge
package edge

import (
	"context"
	"errors"
	"fmt"
)

type client interface {
	Get(ctx context.Context, key string) (string, error)
}

// Store wraps the client.
type Store struct{ c client }

// Get translates the client's error.
func (s Store) Get(ctx context.Context, key string) (string, error) {
	v, err := s.c.Get(ctx, key)
	if err != nil {
		return "", fmt.Errorf("get %s: %v", key, err)
	}
	return v, nil
}

func wrapped(err error) error {
	return fmt.Errorf("get: %w", err) // want `error wrapped with %w in a //bs:edge package`
}

func ctxErrors(ctx context.Context) []error {
	return []error{
		fmt.Errorf("get: %w", ctx.Err()),
		fmt.Errorf("get: %w", context.Canceled),
		fmt.Errorf("get: %w", context.DeadlineExceeded),
		fmt.Errorf("get %d%%: %w", 5, errors.ErrUnsupported), // want `error wrapped with %w`
	}
}

// QueryError carries the outside message.
type QueryError struct{ cause error }

func (e *QueryError) Error() string { return "query: " + e.cause.Error() }

func (e *QueryError) Unwrap() error { return e.cause } // want `error type \*QueryError has an Unwrap method in a //bs:edge package`

type notAnError struct{ inner error }

func (n notAnError) Unwrap() error { return n.inner }
