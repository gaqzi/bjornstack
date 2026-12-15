// Rule: containedctx. Catalog a-ctx-not-stored (go.md ctx-per-call:229):
// ctx is never stored in a struct.

package bad

import "context"

// Client keeps a ctx that outlives the call that made it.
type Client struct {
	ctx  context.Context
	addr string
}

// Get uses the stored ctx instead of one passed per call.
func (c *Client) Get() error { return c.ctx.Err() }
