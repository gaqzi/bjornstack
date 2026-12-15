// Package good starts a server with variadic options.
package good

import "time"

type options struct {
	timeout time.Duration
	retries int
}

// Option changes one of the server's settings.
type Option interface{ apply(*options) }

type retriesOption int

func (o retriesOption) apply(s *options) { s.retries = int(o) }

// WithRetries sets how often a failed request is retried; the default
// is 3.
func WithRetries(n int) Option { return retriesOption(n) }

type timeoutOption time.Duration

func (o timeoutOption) apply(s *options) { s.timeout = time.Duration(o) }

// WithTimeout sets the request timeout; the default is 5s.
func WithTimeout(d time.Duration) Option { return timeoutOption(d) }

// Start listens on addr with the options applied in order over the
// defaults.
func Start(addr string, opts ...Option) error {
	s := options{timeout: 5 * time.Second, retries: 3}
	for _, o := range opts {
		o.apply(&s)
	}
	return nil
}
