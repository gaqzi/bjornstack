package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/web"
)

func TestHandler_ServeHTTP(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/abc", nil)

	web.Handler{}.ServeHTTP(rec, req)

	require.Equal(t, "4", rec.Body.String(), "expected the path's length")
}
