package a

import "context"

// FetchContext fetches the page.
func FetchContext(ctx context.Context, url string) (string, error) { return url, ctx.Err() }

// Fetch fetches the page.
//
// Deprecated: Use FetchContext.
func Fetch(url string) (string, error) {
	return FetchContext(context.Background(), url)
}

// PingContext pings.
func PingContext(ctx context.Context) {}

// Ping pings.
func Ping() { // want `Ping has PingContext beside it but no Deprecated: paragraph in its doc \(ctx-retrofit\)`
	PingContext(context.Background())
}

// SaveContext saves.
func SaveContext(ctx context.Context, v int) error { return nil }

// Save saves.
//
// Deprecated: Use SaveContext.
func Save(v int) error { // want `Save must be one statement calling SaveContext\(context.Background\(\), ...\) \(ctx-retrofit\)`
	if v < 0 {
		return nil
	}
	return SaveContext(context.Background(), v)
}

// LoadContext loads.
func LoadContext(ctx context.Context) error { return nil }

// Load loads. Deprecated: Use LoadContext.
func Load() error { // want `Load has LoadContext beside it but no Deprecated: paragraph` `Load must be one statement calling LoadContext`
	return LoadContext(context.TODO())
}

// Client calls a server.
type Client struct{}

// DoContext does it.
func (c *Client) DoContext(ctx context.Context) error { return nil }

// Do does it.
//
// Deprecated: Use DoContext.
func (c *Client) Do() error { return c.DoContext(context.Background()) }

// Server serves.
type Server struct{}

// Do is not paired with Client.DoContext.
func (Server) Do() error { return nil }

// CloseContext closes.
func CloseContext(ctx context.Context) error { return nil }

// Close closes.
//
// Deprecated: Use CloseContext.
func Close() error { // want `Close must be one statement calling CloseContext`
	return SaveContext(context.Background(), 0)
}

func runContext(ctx context.Context) {}

func run() {}
