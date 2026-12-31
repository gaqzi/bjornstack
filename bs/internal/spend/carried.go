package spend

import (
	"slices"

	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// charactersPerToken is what carried lookups are estimated by.
const charactersPerToken = 4

// lookup says whether what tool answers was looked up, to be carried on.
func lookup(tool transcript.ToolUse) bool {
	switch tool.Name {
	case "Read", "Grep", "Glob", "Bash":
		return true
	case "Agent":
		return tool.AgentType == scout || tool.AgentType == "Explore"
	}

	return false
}

// carried adds to the spans an estimate of what the sessions among files spent
// carrying the results of lookups: each is written once to the 1h cache, at
// the next call, and read from it by each later one until the context is
// compacted. A call that several files hold is charged once.
func (s *Summary) carried(files []transcript.File, prices Prices, given options) {
	charged := map[string]bool{}
	for _, file := range files {
		if file.Subagent {
			continue
		}
		c := context{lookups: map[string]bool{}, answered: map[transcript.Result]bool{}}
		var spans []*Span
		previous := ""
		for i, message := range file.Messages {
			c.take(file, i)
			// A message is several lines, and only its first is the call.
			same := message.ID != "" && message.ID == previous
			if message.Model != synthetic && !same {
				previous = message.ID
				// An earlier call is in the context of later ones all the same.
				if given.counts(message.Time) && (message.ID == "" || !charged[message.ID]) {
					charged[message.ID] = true
					span := s.span(message.Time)
					span.CarriedUSD += c.cost(prices.Models[message.Model], message.Usage)
					spans = append(spans, span)
				}
				c.called()
			}
			for _, tool := range message.Tools {
				c.lookups[tool.ID] = lookup(tool)
			}
		}
		for _, span := range []*Span{&s.Before, &s.After} {
			if slices.Contains(spans, span) {
				span.Sessions++
			}
		}
	}
}

// context is what of the lookups a session's context holds.
type context struct {
	// lookups are the ids of the calls of tools that looked something up.
	lookups  map[string]bool
	answered map[transcript.Result]bool
	// next and held are the tokens the next call writes to the cache, and
	// those it reads from it.
	next, held float64
}

// take takes what came between the message at index i and the one before it.
func (c *context) take(file transcript.File, i int) {
	for _, result := range file.Results {
		// A result written twice is in the context once.
		once := transcript.Result{ToolUseID: result.ToolUseID, Chars: result.Chars}
		if result.After != i || !c.lookups[result.ToolUseID] || c.answered[once] {
			continue
		}
		c.answered[once] = true
		c.next += float64(result.Chars) / charactersPerToken
	}
	if slices.Contains(file.Compactions, i) {
		c.next, c.held = 0, 0
	}
}

// cost is what carrying costs a call that used used, at the price of its
// model, which is nothing for one with no price.
func (c *context) cost(p price, used transcript.Usage) float64 {
	sum := c.next*p.Write1h + c.held*p.CacheRead

	return sum * p.times(used) / 1_000_000
}

// called moves what the call wrote to what later ones read.
func (c *context) called() {
	c.next, c.held = 0, c.next+c.held
}
