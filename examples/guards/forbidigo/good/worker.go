package good

import "sync/atomic"

// Worker runs one job in the background.
type Worker struct{ done atomic.Bool }

// Start runs the job on its own goroutine.
func Start() *Worker {
	w := &Worker{}
	go w.done.Store(true)
	return w
}

// Done reports whether the job has finished.
func (w *Worker) Done() bool { return w.done.Load() }
