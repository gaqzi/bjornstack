package good_test

import (
	"testing"

	"go.uber.org/goleak"
)

// The package starts goroutines, so its tests check that none is left
// running (languages/go.md tool-guards).
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
