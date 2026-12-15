package a

import (
	"errors"
	"fmt"
)

const ledgerBroken = "invariant: ledger total below zero"

func invariantLiteral() {
	panic("invariant: ledger total below zero")
}

func invariantNamedConstant() {
	panic(ledgerBroken)
}

func invariantConcatenatedConstant() {
	panic("invariant: " + "cursor past end")
}

func unreachableLiteral() {
	panic("unreachable")
}

func plainMessage() {
	panic("something went wrong") // want `panic message is not a constant "invariant: <what broke>" or "unreachable"`
}

func prefixWithNothingAfter() {
	panic("invariant: ") // want `panic message is not a constant`
}

func unreachableWithMore() {
	panic("unreachable: default case") // want `panic message is not a constant`
}

func errorValue(err error) {
	panic(err) // want `panic message is not a constant`
}

func formattedInvariant(n int) {
	panic(fmt.Sprintf("invariant: %d below zero", n)) // want `panic message is not a constant`
}

func newError() {
	panic(errors.New("invariant: x")) // want `panic message is not a constant`
}

func inFuncLiteral() func() {
	return func() {
		panic("boom") // want `panic message is not a constant`
	}
}

var atPackageLevel = func() { panic("boom") } // want `panic message is not a constant`

// MustParse panics on misuse at initialisation.
func MustParse(s string) int {
	if s == "" {
		panic(errors.New("empty rule"))
	}
	return len(s)
}

type rule struct{}

// MustCompile on a method counts too.
func (rule) MustCompile(err error) {
	if err != nil {
		panic(err)
	}
}

func mustLowercase() {
	panic("boom") // want `panic message is not a constant`
}

type parser struct{}

type parseError struct{ msg string }

//bs:recover
func (p *parser) recoverErr(errp *error) {
	r := recover()
	if pe, ok := r.(parseError); ok {
		*errp = errors.New(pe.msg)
		return
	}
	panic(r)
}

// middleware recovers in a deferred literal inside a marked function.
//
//bs:recover the outermost HTTP middleware
func middleware(next func()) {
	defer func() {
		if r := recover(); r != nil {
			panic(r)
		}
	}()
	next()
}

func unmarkedRecover() {
	defer func() {
		_ = recover() // want `recover outside a //bs:recover function`
	}()
}

// A marker that is not the doc comment's own line does not count.
// bs:recover
func spacedMarker() {
	_ = recover() // want `recover outside a //bs:recover function`
}

func shadowed() {
	panic := func(string) {}
	panic("not the builtin")
}

// parse unwinds with parseError, which recoverErr asserts to.
func parse(s string) {
	if s == "" {
		panic(parseError{"empty"})
	}
}

type lexError struct{}

//bs:recover
func recoverLex(errp *error) {
	switch r := recover().(type) {
	case nil:
	case lexError:
		*errp = errors.New("lex")
	default:
		panic(r)
	}
}

func lex() {
	panic(lexError{})
}

type otherError struct{}

// A type no //bs:recover function asserts to is not unwinding.
func notRecovered() {
	panic(otherError{}) // want `panic message is not a constant`
}

// An interface asserted to (r.(error)) does not let every error through.
//
//bs:recover
func recoverAnyError(errp *error) {
	if err, ok := recover().(error); ok {
		*errp = err
	}
}

func panicsAnError() {
	panic(errors.New("x")) // want `panic message is not a constant`
}
