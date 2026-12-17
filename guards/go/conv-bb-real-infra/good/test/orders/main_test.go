// Passes c-bb-infra-real (v-bb-real-infra): TestMain starts the
// service's own database for real, once per package, through a helper
// that calls testcontainers-go. Source: languages/go.md tool-bb-infra,
// bb-infra.

package orders_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var dsn string

func TestMain(m *testing.M) {
	ctx := context.Background()
	pg, stop, err := startPostgres(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dsn = pg
	code := m.Run()
	if err := stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}

func startPostgres(ctx context.Context) (string, func() error, error) {
	ctr, err := postgres.Run(ctx, "postgres:17", postgres.BasicWaitStrategies())
	if err != nil {
		return "", nil, fmt.Errorf("start postgres: %w", err)
	}
	stop := func() error { return ctr.Terminate(ctx) }
	conn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return "", nil, fmt.Errorf("read the postgres address: %w", errors.Join(err, stop()))
	}
	return conn, stop, nil
}
