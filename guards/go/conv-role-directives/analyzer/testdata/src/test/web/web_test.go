package web_test

import (
	"net/http/httptest"
	"testing"

	"web"
)

func TestServer(t *testing.T) {
	srv := httptest.NewServer(web.New())
	defer srv.Close()
}
