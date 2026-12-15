// Package good passes c-fail-loud (v-panic-shape): an expected failure
// is an error, each panic says which allowed case it is, and recover
// sits only in a //bs:recover function. Source: languages/go.md
// fail-loud.
package good

import (
	"errors"
	"strconv"
)

// ErrOverdrawn is a failure a caller can expect.
var ErrOverdrawn = errors.New("overdrawn")

// Ledger holds a running total in cents.
type Ledger struct{ totalCents int }

// Withdraw returns ErrOverdrawn, the expected failure, when cents is
// more than the total.
func (l *Ledger) Withdraw(cents int) error {
	if cents > l.totalCents {
		return ErrOverdrawn
	}
	l.totalCents -= cents
	return nil
}

// Check panics when state is unrecoverable, naming the invariant.
func (l *Ledger) Check() {
	if l.totalCents < 0 {
		panic("invariant: ledger total below zero")
	}
}

// Kind cannot fall through its switch.
func Kind(n int) string {
	switch {
	case n < 0:
		return "debit"
	case n >= 0:
		return "credit"
	}
	panic("unreachable")
}

// MustCents is for initialisation; a bad literal is misuse.
func MustCents(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type parseError struct{ msg string }

// Parse unwinds with parseError internally and returns it as an error.
func Parse(s string) (n int, err error) {
	defer recoverParse(&err)
	if s == "" {
		panic(parseError{"empty input"})
	}
	return len(s), nil
}

// recoverParse turns the parser's own panic into an error and
// re-panics anything else.
//
//bs:recover
func recoverParse(errp *error) {
	r := recover()
	if r == nil {
		return
	}
	if pe, ok := r.(parseError); ok {
		*errp = errors.New(pe.msg)
		return
	}
	panic(r)
}
