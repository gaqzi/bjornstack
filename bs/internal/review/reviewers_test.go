package review_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/review"
)

func TestIsReviewer_takes_the_three_reviewers_only(t *testing.T) {
	cases := []struct {
		name, agentType string
		want            bool
	}{
		{name: "takes spec", agentType: "bjornstack:reviewer-spec", want: true},
		{name: "takes quality", agentType: "bjornstack:reviewer-quality", want: true},
		{name: "takes security", agentType: "bjornstack:reviewer-security", want: true},
		{name: "takes no other reviewer", agentType: "bjornstack:reviewer-style"},
		{name: "takes no other agent", agentType: "bjornstack:builder"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := review.IsReviewer(c.agentType)

			require.Equal(t, c.want, got, "expected the agent type to be told apart")
		})
	}
}

// A report is found by these words, so a reviewer told to write otherwise
// would no longer be read.
func TestCollect_reads_the_words_each_agent_file_asks_its_reviewer_for(t *testing.T) {
	cases := []struct {
		name, file string
	}{
		{name: "in the spec reviewer's", file: "../../../plugin/agents/reviewer-spec.md"},
		{name: "in the quality reviewer's", file: "../../../plugin/agents/reviewer-quality.md"},
		{name: "in the security reviewer's", file: "../../../plugin/agents/reviewer-security.md"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data, err := os.ReadFile(c.file)
			require.NoError(t, err)

			text := string(data)

			require.Contains(t, text, "`NO_FINDINGS`", "expected the word for no findings")
			require.Contains(t, text, "`must`", "expected the severity")
			require.Contains(t, text, "`should`", "expected the severity")
		})
	}
}
