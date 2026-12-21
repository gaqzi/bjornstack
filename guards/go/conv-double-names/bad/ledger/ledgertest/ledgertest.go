// Package ledgertest holds the Ledger compliance suite.
package ledgertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/bad/ledger"
)

// LedgerTest runs the compliance suite against newLedger.
func LedgerTest(t *testing.T, newLedger func() ledger.Ledger) {
	t.Run("accepts a posting", func(t *testing.T) {
		require.NoError(t, newLedger().Post(100), "expected the posting to be accepted")
	})
}

// StubLedger fails every posting. Breaks v-double-names (row
// c-doubles-home): a <pkg>test package holds a double.
type StubLedger struct{ Err error }

// Post returns s.Err.
func (s StubLedger) Post(int64) error { return s.Err }

// Seed posts one fixed amount. Breaks v-double-names (row
// c-doubles-home): a <pkg>test package exports a helper that is not in
// the -helpers list of helpers published for outside modules.
func Seed(l ledger.Ledger) error {
	return l.Post(1)
}
