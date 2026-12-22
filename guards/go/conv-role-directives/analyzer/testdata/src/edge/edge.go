// Package edge talks to an outside system.
//
//bs:edge
package edge

import (
	"context"
	"errors"
	"fmt"

	"outside"
)

var errStale = errors.New("stale")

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

// With no module path, only this package is this module.
func identities(query *QueryError) []error {
	return []error{
		fmt.Errorf("get: %w", errStale),
		fmt.Errorf("get: %w", query),
		fmt.Errorf("get: %w", outside.ErrGone), // want `error wrapped with %w in a //bs:edge package`
	}
}

// QueryError carries the outside message.
type QueryError struct{ cause error }

func (e *QueryError) Error() string { return "query: " + e.cause.Error() }

func (e *QueryError) Unwrap() error { return e.cause } // want `error type \*QueryError has an Unwrap method in a //bs:edge package`

type notAnError struct{ inner error }

func (n notAnError) Unwrap() error { return n.inner }
