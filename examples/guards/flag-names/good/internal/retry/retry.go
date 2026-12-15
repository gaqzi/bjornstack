// Package retry takes its settings as arguments; it defines no flags.
package retry

import "time"

// Policy says how often and how long to retry a call.
type Policy struct {
	Attempts int
	Timeout  time.Duration
}
