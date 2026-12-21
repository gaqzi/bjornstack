// Package prices fetches prices from the outside price service.
//
//bs:edge
package prices

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

// Client calls the price service.
type Client struct {
	http *http.Client
	base string
}

// New returns a client for the service at base.
func New(c *http.Client, base string) *Client { return &Client{http: c, base: base} }

// Price returns the price of sku in cents. A failure is a *PriceError,
// except that a cancelled or expired ctx stays reachable with
// errors.Is.
func (c *Client) Price(ctx context.Context, sku string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/prices/"+sku, nil)
	if err != nil {
		return 0, &PriceError{SKU: sku, Reason: err.Error()}
	}
	resp, err := c.http.Do(req)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return 0, fmt.Errorf("price %s: %w", sku, ctx.Err())
	}
	if err != nil {
		return 0, &PriceError{SKU: sku, Reason: fmt.Errorf("call: %v", err).Error()}
	}
	defer func() { _ = resp.Body.Close() }()
	return strconv.Atoi(resp.Header.Get("X-Price"))
}

// PriceError says which SKU the service could not price, keeping the
// outside message as text.
type PriceError struct {
	SKU    string
	Reason string
}

func (e *PriceError) Error() string { return "price " + e.SKU + ": " + e.Reason }
