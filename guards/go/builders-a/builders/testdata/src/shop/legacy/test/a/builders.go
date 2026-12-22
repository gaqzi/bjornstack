// Package a sits in the test/a of the old layout, so it holds no
// builders the rule knows.
package a

type Reviews struct{ stars int }

// WithStars sets the stars.
func (r *Reviews) WithStars(n int) *Reviews {
	r.stars = n
	return r
}

func (r *Reviews) Build() int { return r.stars }
