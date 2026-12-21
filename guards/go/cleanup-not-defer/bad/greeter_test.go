// Rule: languages/go.md test-helper, catalog b-cleanup-not-defer.
// startServer closes the server with defer, so it is closed by the
// time startServer returns and the test's request is refused.
package bad_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/bad"
)

func startServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(bad.Greeter())
	defer srv.Close()
	return srv.URL
}

func TestGreeter_ServeHTTP(t *testing.T) {
	url := startServer(t)

	resp, err := http.Get(url + "/?name=ada")
	require.NoError(t, err, "expected the server to answer")
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "expected to read the body")

	require.Equal(t, "hello ada", string(body), "expected a greeting")
}
