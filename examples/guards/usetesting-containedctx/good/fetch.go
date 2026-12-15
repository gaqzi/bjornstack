// Shared code under test for the usetesting examples.

package good

import "context"

// Fetch fails when ctx is done.
func Fetch(ctx context.Context) error { return ctx.Err() }
