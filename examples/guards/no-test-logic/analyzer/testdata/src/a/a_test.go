package a

import "testing"

func TestIfInBody(t *testing.T) {
	if Sign(1) != 1 { // want `if in a test body`
		t.Fatal("expected 1")
	}
}

func TestSwitchInBody(t *testing.T) {
	switch Sign(1) { // want `switch in a test body`
	case 1:
	default:
		t.Fatal("expected 1")
	}
}

func TestTypeSwitchInBody(t *testing.T) {
	var v any = 1
	switch v.(type) { // want `type switch in a test body`
	case int:
	}
}

func TestSelectInBody(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 1
	select { // want `select in a test body`
	case <-ch:
	default:
	}
}

func TestLoopWithoutRun(t *testing.T) {
	for _, n := range []int{1, 2} { // want `loop in a test body that does not call t.Run`
		_ = Sign(n)
	}
	for i := 0; i < 2; i++ { // want `loop in a test body that does not call t.Run`
		_ = Sign(i)
	}
}

func TestTableLoopCallingRun(t *testing.T) {
	tests := []struct {
		name  string
		in    int
		check func(*testing.T, int)
	}{
		{name: "positive", in: 1, check: func(t *testing.T, got int) {
			if got != 1 {
				t.Errorf("expected 1, got %d", got)
			}
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Sign(tc.in)

			tc.check(t, got)
		})
	}
}

func TestIfInsideSubtest(t *testing.T) {
	t.Run("a case", func(t *testing.T) {
		if Sign(1) != 1 { // want `if in a test body`
			t.Fatal("expected 1")
		}
	})
}

func TestNestedSubtestIsChecked(t *testing.T) {
	t.Run("outer", func(t *testing.T) {
		t.Run("inner", func(t *testing.T) {
			for range 2 { // want `loop in a test body that does not call t.Run`
			}
		})
	})
}

func TestDoubleMayHoldLogic(t *testing.T) {
	double := func(n int) int {
		if n < 0 {
			return 0
		}
		return n
	}

	_ = double(1)
}

func FuzzSeedLoopCallingAdd(f *testing.F) {
	for _, seed := range []int{1, -1} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, n int) {
		if Sign(n) == 0 {
			t.Errorf("expected a sign")
		}
	})
}

func FuzzIfInBody(f *testing.F) {
	if testing.Short() { // want `if in a test body`
		f.Skip()
	}
}

func TestMain(m *testing.M) {
	if testing.Short() {
		return
	}
	m.Run()
}

func BenchmarkLoopIsAllowed(b *testing.B) {
	for b.Loop() {
		_ = Sign(1)
	}
}

func Testlowercase(t *testing.T) {
	if Sign(1) != 1 {
		t.Fatal("not a test: go test ignores Testlowercase")
	}
}

func receiveOne(t *testing.T, ch chan int) int {
	t.Helper()
	select {
	case v := <-ch:
		return v
	default:
		t.Fatal("expected a value")
		return 0
	}
}
