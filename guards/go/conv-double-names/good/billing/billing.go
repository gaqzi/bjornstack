// Package billing charges an order to a ledger.
package billing

import (
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
)

// Charge posts cents to l.
func Charge(l ledger.Ledger, cents int64) error {
	if err := l.Post(cents); err != nil {
		return fmt.Errorf("charge %d: %w", cents, err)
	}
	return nil
}
