// Package good fetches pages and keeps its pre-ctx form as a shim.
package good

import (
	"context"
	"net/http"
)

// GetContext fetches url and returns the status code.
func GetContext(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode, nil
}

// Get fetches url and returns the status code.
//
// Deprecated: Use GetContext, which a caller can cancel.
func Get(url string) (int, error) {
	return GetContext(context.Background(), url)
}

// Client fetches pages from one host.
type Client struct{ Host string }

// HeadContext checks that path exists on the host.
func (c Client) HeadContext(ctx context.Context, path string) error {
	_, err := GetContext(ctx, c.Host+path)
	return err
}

// Head checks that path exists on the host.
//
// Deprecated: Use HeadContext.
func (c Client) Head(path string) error {
	return c.HeadContext(context.Background(), path)
}
