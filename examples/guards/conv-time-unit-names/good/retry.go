// Package good passes c-time-external (v-time-unit-names): a wire
// integer names its unit, and inside the program a period is a
// time.Duration. Source: languages/go.md time-external.
package good

import "time"

// RetryIn is the wire form of a retry policy.
type RetryIn struct {
	TimeoutMillis int   `json:"timeout_millis"`
	CreatedUnix   int64 `json:"created_unix"`
	MaxAgeSeconds int   `json:"max_age_seconds"`
}

// Policy is the retry policy the program computes with.
type Policy struct {
	Timeout   time.Duration
	CreatedAt time.Time
	MaxAge    time.Duration
}

// Scrub turns the wire form into the policy.
func Scrub(in RetryIn) Policy {
	return Policy{
		Timeout:   time.Duration(in.TimeoutMillis) * time.Millisecond,
		CreatedAt: time.Unix(in.CreatedUnix, 0).UTC(),
		MaxAge:    time.Duration(in.MaxAgeSeconds) * time.Second,
	}
}

// Schedule waits delay before the next try.
func Schedule(attempt int, delay time.Duration) time.Duration {
	return time.Duration(attempt) * delay
}
