// Package store talks to the file system.
//
//bs:edge
package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"example.com/shop"
	"example.com/shop/nested"
	"example.com/shop/order"
	shopv2 "example.com/shop/v2"
	"example.com/shopping"
)

var errStale = errors.New("stale")

type parseError struct{}

func (parseError) Error() string { return "parse" }

func ownIdentities(code order.Code, conflict *order.ConflictError, parse parseError) []error {
	return []error{
		fmt.Errorf("get: %w", errStale),
		fmt.Errorf("get: %w", order.ErrNotFound),
		fmt.Errorf("get: %w", (order.ErrNotFound)),
		fmt.Errorf("get: %w", shop.ErrClosed),
		fmt.Errorf("get: %w", code),
		fmt.Errorf("get: %w", conflict),
		fmt.Errorf("get: %w", &order.ConflictError{}),
		fmt.Errorf("get: %w", parse),
	}
}

func outsideIdentities(err error, cart shopping.CartError) []error {
	held := order.ErrNotFound

	return []error{
		fmt.Errorf("get: %w", os.ErrNotExist),             // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w", fs.ErrNotExist),             // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w", err),                        // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w", held),                       // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w", shopping.ErrEmpty),          // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w", cart),                       // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w: %w", order.ErrNotFound, err), // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w: %v", order.ErrNotFound, err),
	}
}

func modulesBelowOurPath(closing shopv2.CloseError, lock nested.LockError) []error {
	return []error{
		fmt.Errorf("get: %w", shopv2.ErrClosed), // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w", closing),          // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w", nested.ErrLocked), // want `error wrapped with %w in a //bs:edge package`
		fmt.Errorf("get: %w", lock),             // want `error wrapped with %w in a //bs:edge package`
	}
}

func ctxErrors(ctx context.Context) error {
	return fmt.Errorf("get: %w", ctx.Err())
}
