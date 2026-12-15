// Package worker starts a goroutine that Close stops and waits for, and
// its tests run goleak (languages/go.md goroutines, tool-guards).
package worker

import "sync"

// Worker sums the numbers sent to it.
type Worker struct {
	in    chan int
	total chan int
	stop  chan struct{}
	wg    sync.WaitGroup
}

// Start starts the summing goroutine; Close stops it.
func Start() *Worker {
	w := &Worker{
		in:    make(chan int),
		total: make(chan int),
		stop:  make(chan struct{}),
	}
	w.wg.Go(w.run)
	return w
}

// Add sends n to the goroutine.
func (w *Worker) Add(n int) { w.in <- n }

// Total returns the sum so far.
func (w *Worker) Total() int { return <-w.total }

// Close stops the goroutine and waits for it to exit.
func (w *Worker) Close() {
	close(w.stop)
	w.wg.Wait()
}

func (w *Worker) run() {
	sum := 0
	for {
		select {
		case n := <-w.in:
			sum += n
		case w.total <- sum:
		case <-w.stop:
			return
		}
	}
}
