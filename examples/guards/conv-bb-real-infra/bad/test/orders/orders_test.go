// Breaks c-bb-infra-real (docs/guards/go-catalog.md, v-bb-real-infra):
// a mocked database driver in a black-box suite (depguard rule
// bb-real-infra), and no TestMain at all (cmd/bb-real-infra).
// Source: languages/go.md tool-bb-infra, bb-infra.
package orders_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOrders_List(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
}
