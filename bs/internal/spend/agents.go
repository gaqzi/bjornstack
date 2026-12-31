package spend

import (
	"slices"
	"strings"

	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// builtIn are the agent types Claude Code comes with.
var builtIn = []string{
	"claude", "claude-code-guide", "Explore", "fork", "general-purpose", "Plan", "statusline-setup", "web-fetch",
}

// agentNames returns what the report calls the agent type of a subagent: its
// name when bjornstack or Claude Code has it, or a named project used it, and
// else other, as the name says something of a project that is not named. files
// are those that count and named the folders of the named projects.
func agentNames(files []transcript.File, named []string) func(agentType string) string {
	ours := map[string]bool{}
	for _, file := range files {
		if file.Subagent && slices.Contains(named, projectOf(file)) {
			ours[file.Type] = true
		}
	}

	return func(agentType string) string {
		switch {
		case agentType == "":
			return "unknown"
		case ours[agentType], strings.HasPrefix(agentType, "bjornstack:"), slices.Contains(builtIn, agentType):
			return agentType
		}

		return "other"
	}
}
