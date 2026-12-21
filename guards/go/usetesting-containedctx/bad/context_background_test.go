// Rule: usetesting context-background. Catalog a-test-ctx (go.md
// test-ctx:614, ctx-sources:266): tests take ctx from t.Context().

package bad_test

import (
	"context"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/usetesting-containedctx/bad"
)

func TestFetchBackground(t *testing.T) {
	t.Parallel()
	if err := bad.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
}
