// Breaks c-time-external (docs/guards/go-catalog.md, v-time-unit-names):
// integers named for a time whose unit the reader must guess.
// Source: languages/go.md time-external.
package bad

// RetryIn is the wire form of a retry policy.
type RetryIn struct {
	Timeout   int   `json:"timeout"`
	CreatedAt int64 `json:"created_at"`
	MaxAge    int   `json:"max_age"`
}

// Schedule waits delay before the next try.
func Schedule(attempt, delay int) int {
	return attempt * delay
}
