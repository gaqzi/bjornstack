// Package ledgertest holds the Ledger compliance suite, published for
// implementations in other modules.
package ledgertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
)

// LedgerTest runs the compliance suite against newLedger.
func LedgerTest(t *testing.T, newLedger func() ledger.Ledger) {
	t.Helper()
	t.Run("accepts a posting", func(t *testing.T) {
		require.NoError(t, newLedger().Post(100), "expected the posting to be accepted")
	})
}
