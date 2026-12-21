package store

import "fmt"

type settings struct{ n int }

// Option is sealed: no suite outside store could exercise it.
type Option interface{ apply(*settings) }

// Timeout is sealed by the method it embeds.
type Timeout interface{ Option }

type retries int

func (r retries) apply(s *settings) { s.n = int(r) }

type timeout int

func (d timeout) apply(s *settings) { s.n = int(d) }

// Shape has an exported method beside the unexported one.
type Shape interface {
	Area() int
	seal()
}

// Labelled embeds an exported method beside its unexported one.
type Labelled interface {
	fmt.Stringer
	seal()
}

type circle struct{}

func (circle) Area() int { return 1 }

func (circle) String() string { return "circle" }

func (circle) seal() {}

type square struct{}

func (square) Area() int { return 1 }

func (square) String() string { return "square" }

func (square) seal() {}
