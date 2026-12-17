// Rule: thelper. Catalog a-golangci-core (go.md tool-guards:68,
// test-helper:568).

package good_test

import "testing"

func mustPositive(t *testing.T, n int) {
	t.Helper()
	if n <= 0 {
		t.Fatalf("got %d, want positive", n)
	}
}

func TestMustPositive(t *testing.T) {
	t.Parallel()
	mustPositive(t, 1)
}
