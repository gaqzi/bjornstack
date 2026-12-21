package a_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger/ledgertest"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/test/a"
)

func TestFakeLedger(t *testing.T) {
	ledgertest.LedgerTest(t, func() ledger.Ledger { return &a.FakeLedger{} })
}
