// Package bad fetches pages and has retrofitted ctx badly.
package bad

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
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

// Get fetches url and returns the status code.
//
// Flagged: ctx-retrofit ("mark the old one deprecated" and "keep the
// old function working by calling the new one with
// context.Background()"), catalog row c-ctx-retrofit (convention
// v-xxx-context). It is not deprecated and keeps its own copy of the
// body, which drifts from the new form.
func Get(url string) (int, error) {
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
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
	// Flagged: ctx-retrofit, catalog row c-ctx-retrofit. context.TODO is
	// not context.Background, and the retrofit says which.
	return c.HeadContext(context.TODO(), path)
}
