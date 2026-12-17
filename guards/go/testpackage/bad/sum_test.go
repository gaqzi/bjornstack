// Rule: testpackage. Catalog a-test-pkg (go.md test-pkg:184; S:
// public-api-surface-testing.md tests-outside-package): tests are in
// package foo_test.

package bad

import "testing"

func TestSum(t *testing.T) {
	t.Parallel()
	if Sum(1, 2) != 3 {
		t.Fatal("wrong sum")
	}
}
