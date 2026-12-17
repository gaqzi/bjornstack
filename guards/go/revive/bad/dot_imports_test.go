// Rule: revive dot-imports. Catalog a-dot-import (go.md
// no-dot-import:1387): no import ., test files included.

package bad_test

import (
	. "strings"
	"testing"
)

func TestUpper(t *testing.T) {
	t.Parallel()
	if ToUpper("a") != "A" {
		t.Fatal("not upper-cased")
	}
}
