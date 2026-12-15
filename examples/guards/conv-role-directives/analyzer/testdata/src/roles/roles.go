// want package:"role\\(edge,domain\\)"

// Package roles holds every directive form Roles reads.
//
//bs:edge
//bs:domain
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

//bs:coordinator // want `directive //bs:coordinator is not in a package or type doc comment`

type Detached struct{}

//bs:coordinator sometimes // want `unknown type directive`
type Misspelled struct{}

//bs:edgy // want `unknown type directive`
type WrongName struct{}
