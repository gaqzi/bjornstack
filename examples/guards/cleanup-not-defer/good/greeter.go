// Package good asks the greeting service for a greeting; its test
// helper follows languages/go.md test-helper (catalog row
// b-cleanup-not-defer, docs/guards/go-catalog.md).
package good

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Greeting asks the greeting service at baseURL to greet name.
func Greeting(ctx context.Context, client *http.Client, baseURL, name string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/?name="+url.QueryEscape(name), nil)
	if err != nil {
		return "", fmt.Errorf("greet %s: %w", name, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("greet %s: %w", name, err)
	}
	body, err := io.ReadAll(resp.Body)
	if err := errors.Join(err, resp.Body.Close()); err != nil {
		return "", fmt.Errorf("greet %s: %w", name, err)
	}
	return string(body), nil
}
