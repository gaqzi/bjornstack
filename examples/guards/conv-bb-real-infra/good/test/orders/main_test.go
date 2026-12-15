// Passes c-bb-infra-real (v-bb-real-infra): TestMain starts the
// service's own database for real, once per package, through a helper
// that calls testcontainers-go. Source: languages/go.md tool-bb-infra,
// bb-infra.
package orders_test

import (
	"context"
	"os"
	"testing"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var dsn string

func TestMain(m *testing.M) {
	ctx := context.Background()
	pg, stop := mustStartPostgres(ctx)
	dsn = pg
	code := m.Run()
	stop()
	os.Exit(code)
}

func mustStartPostgres(ctx context.Context) (string, func()) {
	ctr, err := postgres.Run(ctx, "postgres:17", postgres.BasicWaitStrategies())
	if err != nil {
		panic(err)
	}
	conn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic(err)
	}
	return conn, func() { _ = ctr.Terminate(ctx) }
}
