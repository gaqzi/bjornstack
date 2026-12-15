package a

import "time"

type options struct{ timeout time.Duration }

// Option changes a setting.
type Option interface{ apply(*options) }

type timeoutOption time.Duration

func (o timeoutOption) apply(s *options) { s.timeout = time.Duration(o) }

// WithTimeout sets the timeout.
func WithTimeout(d time.Duration) Option { return timeoutOption(d) }

// New takes variadic options.
func New(addr string, opts ...Option) {}

// ServerConfig carries one function's settings.
type ServerConfig struct{ Timeout time.Duration }

// Serve takes an option struct.
func Serve(addr string, cfg *ServerConfig) {} // want `Serve takes its settings as \*ServerConfig: use variadic Option values with defaults \(func-options\)`

// Opts carries settings.
type Opts struct{}

// Dial takes them by value.
func Dial(o Opts) {} // want `Dial takes its settings as Opts`

// Server serves.
type Server struct{}

// Start is a method taking an option struct.
func (Server) Start(p *StartParams) {} // want `Start takes its settings as \*StartParams`

// StartParams carries Start's settings.
type StartParams struct{}

// Reconfig is no option struct: the name ends in lower case.
type Reconfig struct{}

// Apply takes it.
func Apply(r Reconfig) {}

// ArgsList is not a struct name ending.
type ArgsList struct{}

// List takes it.
func List(a ArgsList) {}

// Configs is a map, not a struct.
type Configs map[string]string

// Load takes a map named like one.
func Load(c Configs) {}

func internal(cfg *ServerConfig) {}

// Mid takes the struct first, not last.
func Mid(cfg ServerConfig, addr string) {}
