// Package a holds the shared test data builders (languages/go.md
// builders-a, builders-ids).
package a

import (
	"time"
	"uuid"

	"github.com/gaqzi/bjornstack/guards/go/builders-a/good/review"
)

// ReviewBuilder builds a review.Review.
type ReviewBuilder struct{ r review.Review }

// Review returns a builder for a five-star review with a static id.
func Review() *ReviewBuilder {
	return &ReviewBuilder{r: review.Review{
		ID:        uuid.MustParse("0193c1a2-7b00-7000-8000-000000000001"),
		Stars:     5,
		CreatedAt: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC),
	}}
}

func (b *ReviewBuilder) WithStars(n int) *ReviewBuilder {
	b.r.Stars = n
	return b
}

func (b *ReviewBuilder) Build() review.Review {
	return b.r
}
