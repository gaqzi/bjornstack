package a

type Clock interface{ Now() int64 }

type FakeClock struct{ T int64 } // want `FakeClock is a test double exported from production code`

type StubMailer struct{} // want `StubMailer is a test double exported`

type SpyLog struct{} // want `SpyLog is a test double exported`

type Mock struct{} // want `Mock is a test double exported`

var MockClock = FakeClock{} // want `MockClock is a test double exported`

func FakeNow() int64 { return 0 } // want `FakeNow is a test double exported`

type fakeClock struct{}

type Faker struct{}

type Mockingbird struct{}

type StubbornRetry struct{}

type Spyglass struct{}

type Real struct{}

func (Real) FakeMethod() {}
