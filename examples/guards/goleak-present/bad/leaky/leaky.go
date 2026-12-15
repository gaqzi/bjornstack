// Package leaky starts a goroutine and its tests run goleak, so check.sh
// passes it; goleak itself then fails the test run on the leak
// (a-goleak, docs/guards/go-catalog.md; languages/go.md goroutines).
package leaky

// Worker sums the numbers sent to it.
type Worker struct {
	in    chan int
	total chan int
}

// Start starts the summing goroutine. Nothing stops it.
func Start() *Worker {
	w := &Worker{in: make(chan int), total: make(chan int)}
	go w.run()
	return w
}

// Add sends n to the goroutine.
func (w *Worker) Add(n int) { w.in <- n }

// Total returns the sum so far.
func (w *Worker) Total() int { return <-w.total }

func (w *Worker) run() {
	sum := 0
	for {
		select {
		case n := <-w.in:
			sum += n
		case w.total <- sum:
		}
	}
}
