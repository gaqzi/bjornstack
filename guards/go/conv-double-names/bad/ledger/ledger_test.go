package ledger_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/bad/ledger"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/bad/ledger/ledgertest"
)

func TestFakeLedger(t *testing.T) {
	ledgertest.LedgerTest(t, func() ledger.Ledger { return &ledger.FakeLedger{} })
}
