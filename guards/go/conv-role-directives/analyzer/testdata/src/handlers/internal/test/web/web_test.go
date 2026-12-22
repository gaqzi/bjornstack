package web_test

import (
	"net/http/httptest"
	"testing"

	"handlers/internal/test/web"
)

func TestServer(t *testing.T) {
	srv := httptest.NewServer(web.New())
	defer srv.Close()
}
