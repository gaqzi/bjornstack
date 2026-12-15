// Rule: revive dot-imports. Catalog a-dot-import.

package good_test

import (
	"strings"
	"testing"
)

func TestUpper(t *testing.T) {
	t.Parallel()
	if strings.ToUpper("a") != "A" {
		t.Fatal("not upper-cased")
	}
}
