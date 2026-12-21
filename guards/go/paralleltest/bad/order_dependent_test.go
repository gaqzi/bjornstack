// Breaks a-shuffle: unit tests depend on the order they run in (go test -shuffle=on).
// Catalog row a-shuffle (guards/go/catalog.md), source go.md test-isolation; strategies/isolated-test-execution.md validate-parallel-safety.

package bad_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/paralleltest/bad"
	"github.com/stretchr/testify/require"
)

// greeted is shared between tests: each test expects the ones above it
// to have run first. Passes in source order, fails in most others.
var greeted []string

func TestGreet_First(t *testing.T) {
	greeted = []string{bad.Greet("ada")}

	require.Len(t, greeted, 1, "expected one greeting")
}

func TestGreet_Second(t *testing.T) {
	greeted = append(greeted, bad.Greet("bo"))

	require.Equal(t, []string{"hello, ada", "hello, bo"}, greeted, "expected two greetings")
}

func TestGreet_Third(t *testing.T) {
	greeted = append(greeted, bad.Greet("cy"))

	require.Equal(t, []string{"hello, ada", "hello, bo", "hello, cy"}, greeted, "expected three greetings")
}

func TestGreet_Fourth(t *testing.T) {
	greeted = append(greeted, bad.Greet("di"))

	require.Equal(t, []string{"hello, ada", "hello, bo", "hello, cy", "hello, di"}, greeted, "expected four greetings")
}
