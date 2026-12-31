package spend

import (
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/tracker"
)

// Issue is one closed in a tracker.
type Issue = tracker.Issue

// Span is what was spent before the scout landed, or from then on.
type Span struct {
	// Since is from when the named projects' spend and landed issues count,
	// zero when the span holds no time.
	Since time.Time `json:"since,omitzero"`
	// USD is what the named projects spent, and Landed how many issues they
	// landed.
	USD    float64 `json:"named_usd"`
	Landed int     `json:"landed"`
	// CarriedUSD estimates what Sessions, the sessions of all counted
	// projects, spent carrying lookups.
	CarriedUSD float64 `json:"carried_usd"`
	Sessions   int     `json:"sessions"`
}

// span is the span that when is in.
func (s *Summary) span(when time.Time) *Span {
	if !s.ScoutLanded.IsZero() && !when.Before(s.ScoutLanded) {
		return &s.After
	}

	return &s.Before
}

// spans sets where the spans start, the named projects' oldest message being
// at oldest.
func (s *Summary) spans(oldest time.Time) {
	switch {
	case oldest.IsZero():
	case s.ScoutLanded.IsZero():
		s.Before.Since = oldest
	case oldest.Before(s.ScoutLanded):
		s.Before.Since, s.After.Since = oldest, s.ScoutLanded
	default:
		s.After.Since = oldest
	}
}

// Since is from when issues count, zero when none does.
func (s Summary) Since() time.Time {
	if !s.Before.Since.IsZero() {
		return s.Before.Since
	}

	return s.After.Since
}

// Count counts those of issues that landed into the span they were closed in.
func (s *Summary) Count(issues []Issue) {
	for _, issue := range issues {
		reason := strings.ToLower(issue.CloseReason)
		if !strings.HasPrefix(reason, "landed on main") && !strings.HasPrefix(reason, "on main") {
			continue
		}
		span := s.span(issue.ClosedAt)
		if !span.Since.IsZero() && !issue.ClosedAt.Before(span.Since) {
			span.Landed++
		}
	}
}
