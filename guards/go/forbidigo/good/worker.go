package good

import (
	"sync"
	"sync/atomic"
)

// Worker runs one job in the background.
type Worker struct {
	wg   sync.WaitGroup
	done atomic.Bool
}

// Start runs the job on its own goroutine.
func Start() *Worker {
	w := &Worker{}
	w.wg.Go(func() { w.done.Store(true) })
	return w
}

// Done reports whether the job has finished.
func (w *Worker) Done() bool { return w.done.Load() }

// Close waits for the job to finish.
func (w *Worker) Close() { w.wg.Wait() }
