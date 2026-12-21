// Breaks a-bb-no-prod-import: a black-box test imports the production package (depguard rule black-box-no-production-import).
// Catalog row a-bb-no-prod-import (guards/go/catalog.md), source go.md bb-package.

package test_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/depguard/bad"
)

func TestOrder(t *testing.T) {
	t.Parallel()

	err := bad.Validate(bad.Order{ID: "o-1", Items: []string{"tea"}})

	if err != nil {
		t.Fatalf("expected a valid order, got %v", err)
	}
}
