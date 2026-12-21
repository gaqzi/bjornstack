// Rule: languages/go.md test-helper, catalog b-cleanup-not-defer.
// startServer closes the server with defer, so it is closed by the
// time startServer returns and the test's request is refused.
package bad_test

import (
	"database/sql"
	"database/sql/driver"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/bad"
)

// stubDriver stands in for a database driver so the test needs no
// external dependency.
type stubDriver struct{}

func (stubDriver) Open(string) (driver.Conn, error) { return stubConn{}, nil }

type stubConn struct{}

func (stubConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (stubConn) Close() error                        { return nil }
func (stubConn) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }

func init() {
	sql.Register("sqlite", stubDriver{})
}

func startServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(bad.Greeter())
	defer srv.Close()
	return srv.URL
}

// openStore closes the database with defer, so the store it returns is
// closed before the test uses it.
func openStore(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err, "expected the database to open")
	defer db.Close()
	return db
}

func TestStore_Open(t *testing.T) {
	db := openStore(t)

	require.NoError(t, db.Ping(), "expected the store to answer a ping")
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
