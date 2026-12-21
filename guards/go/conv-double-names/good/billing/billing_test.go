package billing_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/billing"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
)

// stubLedger fails every posting; a stateless double stays in the test
// file that uses it, unexported.
type stubLedger struct{ err error }

func (s stubLedger) Post(int64) error { return s.err }

func TestCharge(t *testing.T) {
	err := billing.Charge(stubLedger{err: ledger.ErrClosed}, 100)

	require.ErrorIs(t, err, ledger.ErrClosed, "expected the ledger's error to be wrapped")
}
