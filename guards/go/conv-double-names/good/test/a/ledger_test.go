package a_test

import (
	"testing"

	"example.com/guards/conv-double-names/good/ledger"
	"example.com/guards/conv-double-names/good/ledger/ledgertest"
	"example.com/guards/conv-double-names/good/test/a"
)

func TestFakeLedger(t *testing.T) {
	ledgertest.LedgerTest(t, func() ledger.Ledger { return &a.FakeLedger{} })
}
