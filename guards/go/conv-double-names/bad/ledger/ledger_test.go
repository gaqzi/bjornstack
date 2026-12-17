package ledger_test

import (
	"testing"

	"example.com/guards/conv-double-names/bad/ledger"
	"example.com/guards/conv-double-names/bad/ledger/ledgertest"
)

func TestFakeLedger(t *testing.T) {
	ledgertest.LedgerTest(t, func() ledger.Ledger { return &ledger.FakeLedger{} })
}
