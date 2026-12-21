// Breaks a-handler-req-ctx: a handler test builds a request without the test's ctx (forbidigo).
// Catalog row a-handler-req-ctx (guards/go/catalog.md), source go.md test-ctx, test-http.

package bad_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/bad"
	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	bad.Health(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code, "expected no content")
}
