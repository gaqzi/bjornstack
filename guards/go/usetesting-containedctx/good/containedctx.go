// Rule: containedctx. Catalog a-ctx-not-stored (go.md ctx-per-call:229).

package good

import (
	"context"
	"io"
)

// Client takes ctx per call.
type Client struct {
	addr string
}

// Get uses the ctx of this call.
func (c *Client) Get(ctx context.Context) error { return ctx.Err() }

// ctxReader is the one allowed case: a value built inside one call to fit
// an io.Reader, which cannot take a ctx, and never outliving the call.
type ctxReader struct {
	ctx context.Context //nolint:containedctx // per-call adapter for io.Reader (agreed ctx-adapter)
	r   io.Reader
}

func (cr ctxReader) Read(p []byte) (int, error) {
	if err := cr.ctx.Err(); err != nil {
		return 0, err
	}
	return cr.r.Read(p)
}

// Copy stops copying when ctx is cancelled.
func Copy(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	return io.Copy(dst, ctxReader{ctx: ctx, r: src})
}
