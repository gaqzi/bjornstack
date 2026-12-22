package a_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/internal/testsetup/a"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger/ledgertest"
)

func TestFakeLedger(t *testing.T) {
	ledgertest.LedgerTest(t, func() ledger.Ledger { return &a.FakeLedger{} })
}
