// Package review owns product reviews.
package review

import (
	"time"
	"uuid"
)

// Review is one customer's rating of a product.
type Review struct {
	ID        uuid.UUID
	Stars     int
	CreatedAt time.Time
}
