// Package bad starts a server with an option struct and func options.
package bad

import "time"

// Option changes one of the server's settings.
//
// Flagged: func-options ("an Option interface with an unexported
// apply(*options) method, so options can be compared in tests"),
// catalog row c-func-options (convention v-option-interface). A func
// type cannot be compared.
type Option func(*settings)

type settings struct {
	timeout time.Duration
	retries int
}

// WithRetries sets how often a failed request is retried.
func WithRetries(n int) Option { return func(s *settings) { s.retries = n } }

// ServerOptions holds Start's settings.
type ServerOptions struct {
	Timeout time.Duration
	Retries int
}

// Start listens on addr.
//
// Flagged: func-options ("There are no option structs"), catalog row
// c-func-options. A caller must name every setting's zero value or
// know which ones Start replaces with a default.
func Start(addr string, opts *ServerOptions) error { return nil }
