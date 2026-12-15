// Passes a-paralleltest-bb: the test and its subtests call t.Parallel (paralleltest, tparallel).
// Catalog row a-paralleltest-bb (docs/guards/go-catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_Names(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		names []string
		want  string
	}{
		{name: "one person gets one greeting", names: []string{"ada"}, want: "hello, ada\n"},
		{name: "two people get two greetings", names: []string{"ada", "bo"}, want: "hello, ada\nhello, bo\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := greet(t, tc.names...)

			require.Equal(t, tc.want, got, "expected the greetings")
		})
	}
}
