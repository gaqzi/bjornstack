package a

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type saveFunc func(name string) error

func (f saveFunc) Save(name string) error { return f(name) }

func TestAssertInBody(t *testing.T) {
	assert.Equal(t, 1, 1) // want `assert.Equal in test code: use require`
}

func TestAssertMethodInBody(t *testing.T) {
	is := assert.New(t)

	is.Equal(1, 1) // want `assert.Equal in test code: use require`
}

func TestAssertInSubtest(t *testing.T) {
	t.Run("a case", func(t *testing.T) {
		assert.NoError(t, nil) // want `assert.NoError in test code: use require`
	})
}

func TestRequireInBodyPasses(t *testing.T) {
	require.Equal(t, 1, 1)
	require.New(t).Equal(1, 1)
}

func noError(t *testing.T, err error) {
	t.Helper()
	assert.NoError(t, err) // want `assert.NoError in test code: use require`
}

func TestRequireInDouble(t *testing.T) {
	store := saveFunc(func(name string) error {
		require.Equal(t, "ada", name) // want `require.Equal outside the test's own code`
		return nil
	})

	require.NoError(t, Register(store, "ada"))
}

func TestFatalInDouble(t *testing.T) {
	store := saveFunc(func(name string) error {
		t.Fatalf("unexpected Save(%q)", name) // want `t.Fatalf outside the test's own code`
		return nil
	})

	_ = Register(store, "ada")
}

func TestAssertInDoublePasses(t *testing.T) {
	store := saveFunc(func(name string) error {
		assert.Equal(t, "ada", name)
		t.Errorf("unexpected Save(%q)", name)
		return nil
	})

	require.NoError(t, Register(store, "ada"))
}

func TestRequireInGoroutine(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		require.NoError(t, nil) // want `require.NoError outside the test's own code`
	}()
	<-done
}

func TestRequireInEventuallyCondition(t *testing.T) {
	require.Eventually(t, func() bool {
		require.NoError(t, nil) // want `require.NoError outside the test's own code`
		return true
	}, time.Second, time.Millisecond)
}

func TestEventuallyWithTCollects(t *testing.T) {
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Equal(c, 1, 1)
		require.NoError(c, nil)
		require.NoError(t, nil) // want `require.NoError outside the test's own code`
	}, time.Second, time.Millisecond)
}

func TestAssertionFunctionInTableIsTestCode(t *testing.T) {
	check := func(t *testing.T, got int) {
		t.Helper()
		assert.Equal(t, 1, got) // want `assert.Equal in test code: use require`
	}

	check(t, 1)
}

type storeDouble struct {
	t *testing.T
}

func (d *storeDouble) Save(name string) error {
	require.Equal(d.t, "ada", name) // want `require.Equal outside the test's own code`
	d.t.FailNow()                   // want `t.FailNow outside the test's own code`
	return nil
}

type suiteLike struct{ t *testing.T }

func (s *suiteLike) T() *testing.T { return s.t }

func (s *suiteLike) TestSuiteMethod() {
	require.NoError(s.T(), nil)
	assert.NoError(s.T(), nil)
}

func TestMain(m *testing.M) {
	m.Run()
}
