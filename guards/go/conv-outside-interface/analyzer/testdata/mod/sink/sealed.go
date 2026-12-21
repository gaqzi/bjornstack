package sink

import "fmt"

type options struct{ retries int }

// Option is sealed: no other package can implement or call it.
type Option interface{ apply(*options) }

// Timeout is sealed by the method it embeds.
type Timeout interface{ Option }

type retriesOption int

func (r retriesOption) apply(o *options) { o.retries = int(r) }

// WithRetries returns a sealed interface.
func WithRetries(n int) Option { return retriesOption(n) }

// WithTimeout returns an interface sealed by embedding.
func WithTimeout(n int) Timeout { return retriesOption(n) }

// Shape has an exported method beside the unexported one.
type Shape interface { // want `exported interface Shape is implemented by circle in its own package`
	Area() int
	seal()
}

// Labelled embeds an exported method beside its unexported one.
type Labelled interface { // want `exported interface Labelled is implemented by circle in its own package`
	fmt.Stringer
	seal()
}

type circle struct{}

func (circle) Area() int { return 1 }

func (circle) String() string { return "circle" }

func (circle) seal() {}

// NewShape returns a sealed interface that has an exported method.
func NewShape() Shape { return circle{} } // want `NewShape returns interface Shape, which is not marked`

// NewLabelled returns a sealed interface that embeds an exported method.
func NewLabelled() Labelled { return circle{} } // want `NewLabelled returns interface Labelled, which is not marked`

// Anything has no methods, so it is not sealed.
type Anything interface{}

// NewAnything returns a named empty interface.
func NewAnything() Anything { return circle{} } // want `NewAnything returns interface Anything, which is not marked`

type resetter interface {
	reset() // want `method reset of consumer interface resetter is never called through it in this package`
}
