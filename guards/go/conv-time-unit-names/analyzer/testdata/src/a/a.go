package a

import "time"

type Millis int64

type retryIn struct {
	Timeout       int   // want `integer field Timeout is named for a time \(timeout\) but not its unit`
	RetryInterval int32 // want `integer field RetryInterval is named for a time \(interval\)`
	CreatedAt     int64 // want `integer field CreatedAt is named for a time \(at\)`
	MaxAge        *int  // want `integer field MaxAge is named for a time \(age\)`
	TTL, Expiry   uint  // want `integer field TTL` `integer field Expiry`
	TimeoutMillis int
	CreatedUnix   int64
	Backoff       time.Duration
	Deadline      time.Time
	Delay         Millis
	Count         int
	StartAt       float64
	Nested        struct {
		Delay int // want `integer field Delay is named for a time \(delay\)`
	}
}

func wait(timeout int, deadlineSeconds int64, retries int) {} // want `integer parameter timeout is named for a time \(timeout\)`

func (r retryIn) scheduled(at uint64) {} // want `integer parameter at is named for a time \(at\)`

var handler = func(ttl int) {} // want `integer parameter ttl is named for a time \(ttl\)`

type clock interface {
	Sleep(delay int) // want `integer parameter delay is named for a time \(delay\)`
}

func results() (timeout int) { return 0 }

func locals() {
	timeout := 5
	_ = timeout
}

type alias = int

type aliased struct {
	Interval alias // want `integer field Interval is named for a time \(interval\)`
}
