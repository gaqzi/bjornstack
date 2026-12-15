// Rule: testpackage. Catalog a-test-pkg (go.md test-pkg:184).

package good_test

import (
	"testing"

	"example.com/guards/testpackage/good"
)

func TestSum(t *testing.T) {
	t.Parallel()
	if good.Sum(1, 2) != 3 {
		t.Fatal("wrong sum")
	}
}
