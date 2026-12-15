// Passes testifylint checker encoded-compare.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncodedCompare(t *testing.T) {
	got, err := json.Marshal(map[string]string{"name": "ada"})
	require.NoError(t, err, "expected marshal to succeed")

	require.JSONEq(t, `{"name":"ada"}`, string(got), "expected encoded map")
}
