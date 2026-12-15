// Breaks a-ctx-todo: context.TODO ships (forbidigo).
// Catalog row a-ctx-todo (docs/guards/go-catalog.md), source go.md ctx-sources.

package bad

import "context"

// Load fetches the user with id.
func Load(id string) (string, error) {
	return fetch(context.TODO(), id)
}

func fetch(ctx context.Context, id string) (string, error) {
	return id, ctx.Err()
}
