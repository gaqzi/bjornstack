// Rule: usetesting context-background and context-todo. Catalog
// a-test-ctx (go.md test-ctx:614).

package good_test

import (
	"testing"

	"example.com/guards/usetesting-containedctx/good"
)

func TestFetch(t *testing.T) {
	t.Parallel()
	if err := good.Fetch(t.Context()); err != nil {
		t.Fatal(err)
	}
}
