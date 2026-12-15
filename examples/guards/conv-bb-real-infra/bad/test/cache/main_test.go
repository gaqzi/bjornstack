// Breaks c-bb-infra-real (docs/guards/go-catalog.md, v-bb-real-infra):
// the black-box suite imports an in-process imitation (depguard rule
// bb-real-infra), and TestMain starts nothing through testcontainers-go
// (cmd/bb-real-infra). Source: languages/go.md tool-bb-infra, bb-infra.
package cache_test

import (
	"os"
	"testing"

	"github.com/alicebob/miniredis/v2"
)

var redisAddr string

func TestMain(m *testing.M) {
	srv, err := miniredis.Run()
	if err != nil {
		panic(err)
	}
	redisAddr = srv.Addr()
	code := m.Run()
	srv.Close()
	os.Exit(code)
}
