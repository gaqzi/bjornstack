package review_test

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/builders-a/good/internal/testsetup/a"
)

// A random id outside testsetup/a, as a test's scope identity, is not
// flagged: b-builders-static-ids covers the builders only.
func TestReview_BuildsAreIndependent(t *testing.T) {
	scope := uuid.NewV7()
	builder := a.Review()
	first := builder.Build()

	second := builder.WithStars(1).Build()

	require.NotEqual(t, scope, first.ID)
	require.Equal(t, 5, first.Stars, "second build changed the first: %v", second)
}
