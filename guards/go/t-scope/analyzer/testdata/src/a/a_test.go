package a

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubtestUsesOwnT(t *testing.T) {
	t.Run("a case", func(t *testing.T) {
		require.Equal(t, 1, 1)
		t.Errorf("own t")
	})
}

func TestSubtestUsesParentT(t *testing.T) {
	t.Run("a case", func(st *testing.T) {
		require.Equal(t, 1, 1) // want `require.Equal inside t.Run uses the parent's t`
		t.Fatalf("parent")     // want `t.Fatalf inside t.Run uses the parent's t`
		st.Log("own t")
	})
}

func TestSubtestWithUnnamedParam(t *testing.T) {
	t.Run("a case", func(*testing.T) {
		require.NoError(t, nil) // want `require.NoError inside t.Run uses the parent's t`
	})
}

func TestAssertionsBuiltFromParent(t *testing.T) {
	is := require.New(t)

	t.Run("a case", func(t *testing.T) {
		is.Equal(1, 1) // want `is.Equal inside t.Run uses assertions built from the parent's t`
	})
}

func TestAssertionsBuiltInSubtest(t *testing.T) {
	t.Run("a case", func(t *testing.T) {
		is := require.New(t)

		is.Equal(1, 1)
	})
}

func TestNestedSubtestUsesMiddleT(t *testing.T) {
	t.Run("outer", func(outer *testing.T) {
		outer.Run("inner", func(inner *testing.T) {
			require.Equal(outer, 1, 1) // want `require.Equal inside t.Run uses the parent's outer`
		})
	})
}

func TestNestedSubtestUsesTopT(t *testing.T) {
	t.Run("outer", func(outer *testing.T) {
		outer.Run("inner", func(inner *testing.T) {
			require.Equal(t, 1, 1) // want `require.Equal inside t.Run uses the parent's t`
		})
	})
}

func TestCleanupCallsContext(t *testing.T) {
	t.Cleanup(func() {
		_ = t.Context() // want `t.Context\(\) in cleanup is already cancelled`
	})
}

func TestCleanupUsesCapturedContext(t *testing.T) {
	ctx := t.Context()

	t.Cleanup(func() {
		_ = ctx // want `ctx comes from t.Context\(\)`
	})
}

func TestCleanupWithoutCancel(t *testing.T) {
	ctx := t.Context()

	t.Cleanup(func() {
		_ = context.WithoutCancel(ctx)
		_ = context.WithoutCancel(t.Context())
	})
}

func TestCleanupWithOwnContext(t *testing.T) {
	t.Cleanup(func() {
		_ = context.Background()
	})
}

func BenchmarkCleanupCallsContext(b *testing.B) {
	b.Cleanup(func() {
		_ = b.Context() // want `t.Context\(\) in cleanup is already cancelled`
	})
}

func TestContextOutsideCleanup(t *testing.T) {
	ctx := t.Context()

	_ = ctx
}
