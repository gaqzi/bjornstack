// want package:"role\\(edge,domain\\)"

// Package roles holds every directive form Roles reads.
//
//bs:edge
//bs:domain
//bs:projector
package roles

// Checkout has a doc comment above its directive.
//
//bs:coordinator
type Checkout struct{} // want Checkout:"coordinator"

//bs:coordinator handles-failure
type Retrier struct{} // want Retrier:"coordinator\\(handles-failure\\)"

type (
	//bs:coordinator
	Grouped struct{} // want Grouped:"coordinator"
)

// Sink is implemented by another module.
//
//bs:implemented-outside
type Sink interface{ Write() }

type (
	//bs:implemented-outside
	GroupedSink interface{ Write() }
)

// Flag names a feature flag.
type Flag string

// Lone is a flag declared on its own.
//
//bs:flag expires=2027-03-01
const Lone Flag = "lone"

const (
	// InBlock is a flag declared in a block.
	//
	//bs:flag expires=2027-06-01
	InBlock Flag = "in-block"
	Other   Flag = "other"
)

// Recover turns a parser's panic into its error.
//
//bs:recover
func Recover() {}

// Recover is the middleware's last resort.
//
//bs:recover the argument is not checked
func (Checkout) Recover() {}

//bs:coordinator // want `^//bs:coordinator goes on a type: put it in that doc comment, with no blank line before the declaration \(roles\)$`

type Detached struct{}

//bs:flag expires=2027-03-01 // want `^//bs:flag goes on a const: put it in that doc comment, with no blank line before the declaration \(roles\)$`

const DetachedFlag Flag = "detached"

//bs:coordinator sometimes // want `unknown type directive`
type Misspelled struct{}
