package a

import (
	"database/sql"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
)

func tempFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "x")
	if err != nil {
		t.Fatalf("setup: create temp file: %v", err)
	}
	defer f.Close() // want `defer in test helper tempFile runs when the helper returns.*t.Cleanup`
	return f
}

func tempFileTB(tb testing.TB) *os.File {
	tb.Helper()
	f, _ := os.CreateTemp(tb.TempDir(), "x")
	if f != nil {
		defer os.Remove(f.Name()) // want `register teardown with tb.Cleanup`
	}
	return f
}

func cleanedUp(t *testing.T) *os.File {
	t.Helper()
	f, _ := os.CreateTemp(t.TempDir(), "x")
	t.Cleanup(func() {
		defer os.Remove(f.Name())
		f.Close()
	})
	return f
}

var mu sync.Mutex

func locked(t *testing.T) {
	t.Helper()
	mu.Lock()
	defer mu.Unlock()
}

func noHelperCall(t *testing.T) {
	f, _ := os.CreateTemp(t.TempDir(), "x")
	defer f.Close()
}

func TestFile_Write(t *testing.T) {
	t.Helper()
	f := tempFile(t)
	defer f.Close()
}

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

type env struct{ db *sql.DB }

var testDB *sql.DB

// freePort is the brief's exact shape. good/ cannot hold it without a
// nolint that violates conv-agreed-deviation.
func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("setup: listen: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func freePortChecked(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("setup: listen: %v", err)
	}
	defer func() { _ = l.Close() }()
	addr, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("setup: not a TCP address")
	}
	return addr.Port
}

func metricsScrape(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	res, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatalf("scrape: %v", err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("scrape: read: %v", err)
	}
	return string(b)
}

func metricsScrapeExplicit(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	res, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatalf("scrape: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("scrape: read: %v", err)
	}
	return string(b)
}

func openStoreReturnsDB(t *testing.T) *sql.DB {
	t.Helper()
	db, _ := sql.Open("x", "y")
	defer db.Close() // want `defer in test helper openStoreReturnsDB runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	return db
}

func openStoreReturnsLiteral(t *testing.T) *Store {
	t.Helper()
	db, _ := sql.Open("x", "y")
	defer db.Close() // want `defer in test helper openStoreReturnsLiteral runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	return &Store{db: db}
}

func openStoreReturnsConstructed(t *testing.T) *Store {
	t.Helper()
	db, _ := sql.Open("x", "y")
	defer db.Close() // want `defer in test helper openStoreReturnsConstructed runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	return NewStore(db)
}

func openStoreSetsField(t *testing.T, e *env) {
	t.Helper()
	db, _ := sql.Open("x", "y")
	defer db.Close() // want `defer in test helper openStoreSetsField runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	e.db = db
}

func openStoreSetsGlobal(t *testing.T) {
	t.Helper()
	db, _ := sql.Open("x", "y")
	defer db.Close() // want `defer in test helper openStoreSetsGlobal runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	testDB = db
}

func openStoreExplicitForm(t *testing.T) *sql.DB {
	t.Helper()
	db, _ := sql.Open("x", "y")
	defer func() { _ = db.Close() }() // want `defer in test helper openStoreExplicitForm runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	return db
}

func openStoreViaLocal(t *testing.T) *Store {
	t.Helper()
	db, _ := sql.Open("x", "y")
	defer db.Close() // want `defer in test helper openStoreViaLocal runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	s := &Store{db: db}
	return s
}

func scrapeBytes(t *testing.T, srv *httptest.Server) ([]byte, error) {
	t.Helper()
	res, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatalf("scrape: %v", err)
	}
	defer res.Body.Close()
	return io.ReadAll(res.Body)
}

func isTCPListener(t *testing.T) bool {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("setup: listen: %v", err)
	}
	defer l.Close()
	_, ok := l.Addr().(*net.TCPAddr)
	return ok
}

type scrape struct {
	status int
	body   string
}

func metricsScrapeStruct(t *testing.T, srv *httptest.Server) scrape {
	t.Helper()
	res, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatalf("scrape: %v", err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("scrape: read: %v", err)
	}
	return scrape{status: res.StatusCode, body: string(b)}
}

func postWithdraw(t *testing.T, c *http.Client, url string) (int, string) {
	t.Helper()
	res, err := c.Post(url, "text/plain", nil)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("post: read: %v", err)
	}
	return res.StatusCode, string(body)
}

func startServerReturnsURL(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close() // want `defer in test helper startServerReturnsURL runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	return srv.URL
}

type conn struct{ events chan string }

func (c *conn) Close() error {
	close(c.events)
	return nil
}

func dial() *conn { return &conn{events: make(chan string)} }

func dialReturnsEvents(t *testing.T) chan string {
	t.Helper()
	c := dial()
	defer c.Close() // want `defer in test helper dialReturnsEvents runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	return c.events
}

func scrapeReturnsRequest(t *testing.T, srv *httptest.Server) *http.Request {
	t.Helper()
	res, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatalf("scrape: %v", err)
	}
	defer res.Body.Close() // want `defer in test helper scrapeReturnsRequest runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup \(test-helper\)`
	return res.Request
}
