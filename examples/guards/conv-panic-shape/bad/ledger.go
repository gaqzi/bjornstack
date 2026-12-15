// Breaks c-fail-loud (docs/guards/go-catalog.md, v-panic-shape): panics
// that do not say which allowed case they are, and a recover outside a
// //bs:recover function. Source: languages/go.md fail-loud.
package bad

import (
	"errors"
	"fmt"
)

// ErrOverdrawn is a failure a caller can expect.
var ErrOverdrawn = errors.New("overdrawn")

// Ledger holds a running total in cents.
type Ledger struct{ totalCents int }

// Withdraw panics on an expected failure instead of returning it.
func (l *Ledger) Withdraw(cents int) {
	if cents > l.totalCents {
		panic(ErrOverdrawn)
	}
	l.totalCents -= cents
}

// Check names no invariant.
func (l *Ledger) Check() {
	if l.totalCents < 0 {
		panic(fmt.Sprintf("bad total %d", l.totalCents))
	}
}

// Kind has no default case to reach.
func Kind(n int) string {
	switch {
	case n < 0:
		return "debit"
	case n >= 0:
		return "credit"
	}
	panic("impossible")
}

// SafeApply swallows a panic in an unmarked function.
func SafeApply(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	f()
	return nil
}
