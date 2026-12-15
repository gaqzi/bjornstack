// Passes testifylint checker go-require.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The goroutine hands its result back; the test goroutine asserts.
func TestGoRequireInGoroutine(t *testing.T) {
	got := make(chan string, 1)
	var wg sync.WaitGroup
	wg.Go(func() { got <- "ab" + "c" })
	wg.Wait()

	require.Equal(t, "abc", <-got, "expected the joined word")
}

// A handler reports with assert, which only marks the test failed.
func TestGoRequireInHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method, "expected a GET")
	}))
	t.Cleanup(srv.Close)

	resp, err := srv.Client().Get(srv.URL)
	require.NoError(t, err, "expected the request to succeed")
	require.NoError(t, resp.Body.Close(), "expected the body to close")
}
