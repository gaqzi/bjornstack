// Passes a-handler-req-ctx: the request carries t.Context() (forbidigo).
// Catalog row a-handler-req-ctx (docs/guards/go-catalog.md), source go.md test-ctx, test-http.

package good_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/guards/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil)

	good.Health(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code, "expected no content")
}
