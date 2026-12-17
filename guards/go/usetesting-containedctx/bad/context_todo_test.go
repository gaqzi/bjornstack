// Rule: usetesting context-todo. Catalog a-test-ctx (go.md test-ctx:614,
// ctx-sources:266): tests take ctx from t.Context().

package bad_test

import (
	"context"
	"testing"

	"example.com/guards/usetesting-containedctx/bad"
)

func TestFetchTODO(t *testing.T) {
	t.Parallel()
	if err := bad.Fetch(context.TODO()); err != nil {
		t.Fatal(err)
	}
}
