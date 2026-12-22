// Black-box test of the web package: under internal/test/, serving the
// real handler on a port is what the rule asks for. The handler's
// cases are in web's own tests; this file keeps the path over HTTP.

package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/web"
)

func TestServer(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(web.Handler{})
	t.Cleanup(srv.Close)

	resp, err := srv.Client().Get(srv.URL + "/abc")

	require.NoError(t, err, "expected the server to answer")
	require.NoError(t, resp.Body.Close(), "expected the body to close")
	require.Equal(t, http.StatusOK, resp.StatusCode, "expected 200")
}
