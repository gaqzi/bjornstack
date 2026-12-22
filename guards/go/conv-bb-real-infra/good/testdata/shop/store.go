// Package shop is the service whose black-box tests are under internal/test/.
// Its
// Postgres driver in go.mod is why bb-real-infra checks their TestMain.
package shop

import (
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// Open returns a handle on the service's Postgres database at dsn. It
// does not connect; it fails when dsn does not parse. The caller closes
// the handle.
func Open(dsn string) (*sql.DB, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse the database address: %w", err)
	}
	return stdlib.OpenDB(*cfg), nil
}
