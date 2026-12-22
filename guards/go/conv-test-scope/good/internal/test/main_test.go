// Holds no cases: TestMain starts the system once for the package
// (go.md bb-infra).

package test_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/internal/testsetup"
)

var shop *testsetup.Shop

func TestMain(m *testing.M) {
	started, stop, err := testsetup.Start(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	shop = started
	code := m.Run()
	if err := stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}
