// Package bad holds a coordinator whose test breaks languages/go.md
// test-require and coord-doubles (catalog rows b-require-in-tests and
// b-testify-in-doubles, docs/guards/go-catalog.md).
package bad

import (
	"context"
	"fmt"
)

// SaveFunc stores a user's email.
type SaveFunc func(ctx context.Context, email string) error

// Signup stores the email through save.
func Signup(ctx context.Context, save SaveFunc, email string) (string, error) {
	if err := save(ctx, email); err != nil {
		return "", fmt.Errorf("signup %s: %w", email, err)
	}
	return "welcome " + email, nil
}
