// Rule: revive context-as-argument with allow-types-before. Catalog
// a-ctx-first: a test helper takes t first, then ctx.

package good_test

import (
	"context"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/revive/good"
)

func fetch(t *testing.T, ctx context.Context, id string) {
	t.Helper()
	if err := good.Fetch(ctx, id); err != nil {
		t.Fatalf("fetch %s: %v", id, err)
	}
}

func TestFetch(t *testing.T) {
	t.Parallel()
	fetch(t, t.Context(), "a")
}
