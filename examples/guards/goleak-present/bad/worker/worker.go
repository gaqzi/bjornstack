// Package worker starts a goroutine, but its tests never run goleak, so
// check.sh flags it (b-goleak-present, docs/guards/go-catalog.md;
// languages/go.md tool-guards and goroutines).
package worker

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
