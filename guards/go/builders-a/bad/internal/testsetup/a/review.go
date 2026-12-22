// Package a holds the shared test data builders. This one breaks
// b-builders-a and b-builders-static-ids (guards/go/catalog.md;
// languages/go.md builders-a, builders-ids).
package a

import (
	"testing"
	"time"
	"uuid"

	"github.com/gaqzi/bjornstack/guards/go/builders-a/bad/review"
)

// ReviewBuilder builds a review.Review.
type ReviewBuilder struct{ r review.Review }

// Review returns a builder for a five-star review.
func Review() *ReviewBuilder {
	return &ReviewBuilder{r: review.Review{
		ID:        uuid.NewV7(), // b-builders-static-ids: a random default id
		Stars:     5,
		CreatedAt: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC),
	}}
}

// WithStars sets the rating. b-builders-a: a doc comment on a method.
func (b *ReviewBuilder) WithStars(n int) *ReviewBuilder {
	b.r.Stars = n
	return b
}

// Build returns the review. b-builders-a: takes *testing.T, returns a
// pointer, and has a doc comment.
func (b *ReviewBuilder) Build(t *testing.T) *review.Review {
	t.Helper()
	r := b.r
	return &r
}
