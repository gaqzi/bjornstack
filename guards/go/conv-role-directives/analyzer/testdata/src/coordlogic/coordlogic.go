// Package coordlogic holds coordinators that branch.
package coordlogic

import (
	"context"
	"errors"
)

var errEmpty = errors.New("empty")

type order struct{ lines []int }

// Checkout coordinates a checkout.
//
//bs:coordinator
type Checkout struct {
	carts func(ctx context.Context, id string) (order, error)
	total func(order) (int, error)
}

// Run runs a checkout.
func (c *Checkout) Run(ctx context.Context, id string) (int, error) {
	o, err := c.carts(ctx, id)
	if err != nil {
		return 0, err
	}
	if len(o.lines) == 0 { // want `if in coordinator method Run branches on more than err or ok`
		return 0, errEmpty
	}
	for range o.lines { // want `loop in coordinator method Run`
	}
	for i := 0; i < 2; i++ { // want `loop in coordinator method Run`
	}
	switch id { // want `switch in coordinator method Run`
	case "x":
	}
	var v any = id
	switch v.(type) { // want `switch in coordinator method Run`
	}
	if errors.Is(err, errEmpty) { // want `if in coordinator method Run branches`
		return 0, err
	}
	return c.total(o)
}

// Lookup uses a bare ok.
func (c *Checkout) Lookup(m map[string]int, k string) int {
	v, ok := m[k]
	if !ok {
		return 0
	}
	if err := c.check(); err == nil {
		return v
	}
	return v
}

func (c *Checkout) check() error { return nil }

func helper(xs []int) int {
	n := 0
	for range xs {
		n++
	}
	return n
}

// Retry handles a failure.
//
//bs:coordinator handles-failure
type Retry struct {
	run func() error
}

// Do branches on the failure's identity.
func (r Retry) Do() error {
	err := r.run()
	if errors.Is(err, errEmpty) {
		return nil
	}
	var target *timeoutError
	if !errors.As(err, &target) {
		return err
	}
	if err == nil && r.run != nil { // want `if in coordinator method Do branches`
		return nil
	}
	return err
}

type timeoutError struct{}

func (*timeoutError) Error() string { return "timeout" }
