// Package prices fetches prices from the outside price service.
//
//bs:edge
package prices

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

type doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client calls the price service.
type Client struct {
	http doer
	base string
}

// New returns a client for the service at base.
func New(http doer, base string) *Client { return &Client{http: http, base: base} }

// Price returns the price of sku in cents.
func (c *Client) Price(ctx context.Context, sku string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/prices/"+sku, nil)
	if err != nil {
		return 0, &PriceError{SKU: sku, cause: err}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// Rule: languages/go.md err-wrap-verb; catalog row c-err-edge-verb.
		// %w at the edge passes the transport's identity on.
		return 0, fmt.Errorf("price %s: %w", sku, err)
	}
	defer resp.Body.Close()
	return strconv.Atoi(resp.Header.Get("X-Price"))
}

// PriceError says which SKU the service could not price.
type PriceError struct {
	SKU   string
	cause error
}

func (e *PriceError) Error() string { return "price " + e.SKU + ": " + e.cause.Error() }

// Unwrap breaks err-unwrap (catalog row c-err-edge-verb): at the edge an
// error type keeps the outside message and has no Unwrap.
func (e *PriceError) Unwrap() error { return e.cause }
