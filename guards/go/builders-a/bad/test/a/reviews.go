package a

import "github.com/gaqzi/bjornstack/guards/go/builders-a/bad/review"

// Reviews builds a list of review.Review. b-builders-a: a builder type's
// name ends in Builder.
type Reviews struct{ reviews []review.Review }

func (r *Reviews) Build() []review.Review {
	return r.reviews
}
