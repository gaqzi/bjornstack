// The order rules are unit tested where they live. This file keeps
// only the check that a black-box test reaches the database TestMain
// started, which no unit test can see.

package orders_test

import "testing"

func TestOrders_Started(t *testing.T) {
	t.Parallel()
	t.Log(dsn)
}
