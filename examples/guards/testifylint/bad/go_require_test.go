// Breaks testifylint checker go-require.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// require.* calls t.FailNow, which must run on the test goroutine.
func TestGoRequireInGoroutine(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		require.Equal(t, "abc", "ab"+"c", "expected the joined word")
	}()
	<-done
}

// An HTTP handler runs on the server goroutine, not the test one.
func TestGoRequireInHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method, "expected a GET")
	}))
	t.Cleanup(srv.Close)

	resp, err := srv.Client().Get(srv.URL)
	require.NoError(t, err, "expected the request to succeed")
	require.NoError(t, resp.Body.Close(), "expected the body to close")
}
