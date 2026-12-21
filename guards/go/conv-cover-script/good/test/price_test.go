// One case, kept small on purpose: the example has no unit tests, and
// this black-box case is the one script/cover counts towards package
// price's coverage through -coverpkg.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/price"
)

func TestPrice_Gross(t *testing.T) {
	t.Parallel()

	got := price.Gross(10000, 2500)

	require.Equal(t, 12500, got, "expected 25% VAT on 100.00 to make 125.00")
}
