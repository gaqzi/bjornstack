package analyzer_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-time-unit-names/analyzer"
)

type match struct {
	Word string
	OK   bool
}

func TestTimeWord_ANameWithNoTimeWordDoesNotMatch(t *testing.T) {
	word, ok := analyzer.TimeWord("Count")

	require.Equal(t, match{}, match{word, ok}, "expected Count to name no time")
}

func TestTimeWord(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want match
	}{
		{"a camel-case suffix matches", "RetryTimeout", match{"timeout", true}},
		{"an all-lower name matches whole", "timeout", match{"timeout", true}},
		{"an acronym at the end is one word", "maxTTL", match{"ttl", true}},
		{"an acronym before a word splits off", "HTTPTimeout", match{"timeout", true}},
		{"At after a word matches", "CreatedAt", match{"at", true}},
		{"at inside a lower-case word does not", "format", match{}},
		{"Age inside one word does not", "Stage", match{}},
		{"an underscore splits", "retry_delay", match{"delay", true}},
		{"a unit suffix does not match", "TimeoutMillis", match{}},
		{"Unix after At does not match", "CreatedAtUnix", match{}},
		{"a time word not at the end does not match", "DeadlineCount", match{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			word, ok := analyzer.TimeWord(tc.in)

			require.Equal(t, tc.want, match{word, ok}, "expected the time word to match")
		})
	}
}
