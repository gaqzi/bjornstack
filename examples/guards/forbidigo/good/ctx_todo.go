// Passes a-ctx-todo: the caller passes ctx (forbidigo).
// Catalog row a-ctx-todo (docs/guards/go-catalog.md), source go.md ctx-sources.

package good

import "context"

// Load fetches the user with id.
func Load(ctx context.Context, id string) (string, error) {
	return fetch(ctx, id)
}

func fetch(ctx context.Context, id string) (string, error) {
	return id, ctx.Err()
}
