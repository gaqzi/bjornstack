// Breaks a-no-gocmp-prod: a test compares errors with cmpopts (depguard rule no-cmpopts-in-tests).
// Catalog row a-no-gocmp-prod (docs/guards/go-catalog.md), source go.md test-protobuf, err-equate-errors.

package bad_test

import (
	"testing"

	"example.com/guards/depguard/bad"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestValidate(t *testing.T) {
	err := bad.Validate(bad.Order{})

	if diff := cmp.Diff(bad.ErrNoItems, err, cmpopts.EquateErrors()); diff != "" {
		t.Fatalf("expected no items (-want +got):\n%s", diff)
	}
}
