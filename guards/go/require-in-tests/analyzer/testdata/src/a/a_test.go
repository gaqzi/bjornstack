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
		assert.NoError(t, nil) // want `assert.NoError in test code: use require, or //nolint with the reason the failures are collected \(test-require\)`
	})
}

func TestRequireInBodyPasses(t *testing.T) {
	require.Equal(t, 1, 1)
	require.New(t).Equal(1, 1)
}

func noError(t *testing.T, err error) {
	t.Helper()
	assert.NoError(t, err) // want `assert.NoError in test code: use require, or //nolint with the reason the failures are collected \(test-require\)`
}

func TestRequireInDouble(t *testing.T) {
	store := saveFunc(func(name string) error {
		require.Equal(t, "ada", name) // want `require.Equal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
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
		require.NoError(t, nil) // want `require.NoError outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	}()
	<-done
}

func TestRequireInEventuallyCondition(t *testing.T) {
	require.Eventually(t, func() bool {
		require.NoError(t, nil) // want `require.NoError outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
		return true
	}, time.Second, time.Millisecond)
}

func TestEventuallyWithTCollects(t *testing.T) {
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Equal(c, 1, 1)
		require.NoError(c, nil)
		require.NoError(t, nil) // want `require.NoError outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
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
	d.t.Helper()
	require.Equal(d.t, "ada", name) // want `require.Equal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	d.t.FailNow()                   // want `t.FailNow outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return nil
}

func TestRegister(t *testing.T) {
	require.NoError(t, Register(&storeDouble{t: t}, "ada"))
}

type suiteLike struct{ t *testing.T }

func (s *suiteLike) T() *testing.T { return s.t }

func (s *suiteLike) TestSuiteMethod() {
	require.NoError(s.T(), nil)
	assert.NoError(s.T(), nil)
}

func TestCleanupOnTIsTestCode(t *testing.T) {
	t.Cleanup(func() {
		require.NoError(t, nil)
	})
}

func BenchmarkCleanupOnBIsTestCode(b *testing.B) {
	b.Cleanup(func() {
		require.NoError(b, nil)
	})
}

func FuzzCleanupOnFIsTestCode(f *testing.F) {
	f.Cleanup(func() {
		require.NoError(f, nil)
	})
}

func TestCleanupOnTBIsTestCode(t *testing.T) {
	register := func(tb testing.TB) {
		tb.Cleanup(func() {
			require.NoError(tb, nil)
		})
	}

	register(t)
}

func TestAssertInCleanup(t *testing.T) {
	t.Cleanup(func() {
		assert.NoError(t, nil) // want `assert.NoError in test code: use require, or //nolint with the reason the failures are collected \(test-require\)`
	})
}

func TestRequireInGoroutineInCleanup(t *testing.T) {
	t.Cleanup(func() {
		go func() {
			require.NoError(t, nil) // want `require.NoError outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
		}()
	})
}

func TestCleanupOnOtherTypeIsNotTestCode(t *testing.T) {
	pool := &Pool{}

	pool.Cleanup(func() {
		t.Fatal("leak") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	})
}

type env struct{ t *testing.T }

func (e *env) exec(path string) string {
	e.t.Helper()
	if path == "" {
		e.t.Fatal("empty path")
	}

	return path
}

func (e *env) lookup(path string) string {
	if path == "" {
		e.t.Fatal("empty path")
	}

	return path
}

func (e *env) check(got string) {
	assert.Equal(e.t, "ok", got) // want `assert.Equal in test code: use require`
}

func TestFixtureMethodMayStopTheTest(t *testing.T) {
	fx := &env{t: t}

	require.Equal(t, "/healthz", fx.exec("/healthz"))
	require.Equal(t, "/ready", fx.lookup("/ready"))
	fx.check("ok")
}

type anyFixture struct{ t *testing.T }

func (f *anyFixture) String() string {
	f.t.Fatal("no string") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return ""
}

func TestFixturePassedAsAnyIsReported(t *testing.T) {
	fx := &anyFixture{t: t}

	require.Equal(t, fx, fx)
}

type localFixture struct{ t *testing.T }

func (f *localFixture) Save(name string) error {
	f.t.Fatal("no save")
	return nil
}

func useStore(t *testing.T, s Store) {
	t.Helper()
	require.NoError(t, s.Save("ada"))
}

func TestFixturePassedToTestFileHelperStaysClean(t *testing.T) {
	useStore(t, &localFixture{t: t})
}

func captureStderr(t *testing.T) func() string {
	return func() string {
		t.Fatal("no stderr")
		return ""
	}
}

func TestReturnedClosureMayStopTheTest(t *testing.T) {
	read := captureStderr(t)

	require.Equal(t, "", read())
}

func TestLocalLiteralTheTestCallsIsTestCode(t *testing.T) {
	check := func() {
		require.NoError(t, nil)
	}
	look := func() {
		assert.Equal(t, 1, 1) // want `assert.Equal in test code: use require`
	}

	check()
	look()
}

func TestInlineDoubleStartingWithHelperIsReported(t *testing.T) {
	save := func(name string) error {
		t.Helper()
		require.Equal(t, "ada", name) // want `require.Equal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
		return nil
	}

	require.NoError(t, Signup(save, "ada"))
}

type runner struct{ t *testing.T }

func (r *runner) run() {
	require.NoError(r.t, nil) // want `require.NoError outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
}

func TestMethodStartedWithGoIsReported(t *testing.T) {
	r := &runner{t: t}

	go r.run()
}

type valueDouble struct{ t *testing.T }

func (d *valueDouble) Save(name string) error {
	d.t.Fatalf("unexpected Save(%q)", name) // want `t.Fatalf outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return nil
}

func TestMethodValuePassedOutIsReported(t *testing.T) {
	d := &valueDouble{t: t}

	require.NoError(t, Register2(d.Save))
}

type fieldDouble struct{ t *testing.T }

func (d *fieldDouble) Save(name string) error {
	d.t.Fatal("unexpected Save") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return nil
}

func TestStructFieldDoubleIsReported(t *testing.T) {
	New(Deps{Store: &fieldDouble{t: t}})
}

type varDouble struct{ t *testing.T }

func (d *varDouble) Save(name string) error {
	d.t.Fatal("unexpected Save") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return nil
}

func TestInterfaceVariableDoubleIsReported(t *testing.T) {
	var s Store = &varDouble{t: t}

	require.NoError(t, Register(s, "ada"))
}

type helperDouble struct{ t *testing.T }

func (d *helperDouble) Save(name string) error {
	d.t.Fatal("unexpected Save") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return nil
}

func newStore(t *testing.T) Store {
	return &helperDouble{t: t}
}

func TestHelperReturningInterfaceDoubleIsReported(t *testing.T) {
	require.NoError(t, Register(newStore(t), "ada"))
}

type anyDouble struct{ t *testing.T }

func (d *anyDouble) Save(name string) error {
	d.t.Fatal("unexpected Save") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return nil
}

func TestEmptyInterfaceDoubleIsReported(t *testing.T) {
	require.NoError(t, RegisterAny(&anyDouble{t: t}))
}

type printed struct{ t *testing.T }

func (p *printed) String() string {
	p.t.Fatal("unexpected String") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return ""
}

func TestDoublePrintedThroughAnyIsReported(t *testing.T) {
	Print(&printed{t: t})
}

type runDouble struct{ t *testing.T }

func (d *runDouble) Run() {
	d.t.Fatal("unexpected Run") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
}

func TestMethodValueInVariableIsReported(t *testing.T) {
	d := &runDouble{t: t}
	f := d.Run

	RunFunc(f)
}

func TestLiteralInCompositeHandedOutIsReported(t *testing.T) {
	fs := []func(){func() {
		t.Fatal("x") // want `t.Fatal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	}}

	for _, f := range fs {
		RunFunc(f)
	}
}

func TestLiteralInCompositeTheTestCallsStaysClean(t *testing.T) {
	fs := []func(){func() {
		t.Fatal("x")
	}}

	for _, f := range fs {
		f()
	}
}

type embedded struct{ t *testing.T }

func (e embedded) Save(name string) error {
	require.Equal(e.t, "ada", name) // want `require.Equal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return nil
}

type outer struct{ embedded }

func TestPromotedMethodDoubleIsReported(t *testing.T) {
	require.NoError(t, Register(&outer{embedded{t}}, "ada"))
}

type genDouble struct{ t *testing.T }

func (d *genDouble) Save(name string) error {
	require.Equal(d.t, "ada", name) // want `require.Equal outside the test's own code \(a double, goroutine or Eventually condition\): report with assert or t.Errorf \(coord-doubles\)`
	return nil
}

func TestDoublePassedToGenericFunctionIsReported(t *testing.T) {
	require.NoError(t, Gen(&genDouble{t: t}))
}

type cleanupDouble struct{ t *testing.T }

func (d *cleanupDouble) Save(name string) error {
	d.t.Cleanup(func() {
		require.Equal(d.t, "ada", name)
	})
	return nil
}

func TestCleanupInDoubleIsTestCode(t *testing.T) {
	require.NoError(t, Register(&cleanupDouble{t: t}, "ada"))
}

func TestMain(m *testing.M) {
	m.Run()
}
