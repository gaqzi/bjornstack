package ledgertest

import (
	"testing"

	"shop/ledger"
)

func LedgerTest(t *testing.T, newLedger func() ledger.Ledger) {}

func NewServer() {}

func Seed(t *testing.T) {} // want `Seed exported from ledgertest`

type FakeLedger struct{} // want `FakeLedger is a test double exported`

const Tenant = "t" // want `Tenant exported from ledgertest`

func OtherTest(x int) {} // want `OtherTest exported from ledgertest`

func Test(t *testing.T) {} // want `Test exported from ledgertest`

func helper() {}
