// Package good follows v-goroutine-groups: every goroutine starts from
// a group, and the starting function or the owner's Close waits for it.
package good

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

// Drainer empties a queue in the background.
type Drainer struct {
	queue  chan string
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewDrainer starts the drain loop; Close stops it and waits.
func NewDrainer(ctx context.Context) *Drainer {
	ctx, cancel := context.WithCancel(ctx)
	d := &Drainer{queue: make(chan string), cancel: cancel}
	d.wg.Go(func() { d.drain(ctx) })
	return d
}

// Close stops the drain loop and waits for it to exit.
func (d *Drainer) Close() {
	d.cancel()
	d.wg.Wait()
}

func (d *Drainer) drain(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-d.queue:
		}
	}
}

// RunAll runs every task in its own goroutine and returns when all of
// them have. A task that panics crashes the program.
func RunAll(tasks []func()) {
	var wg sync.WaitGroup
	wg.Add(len(tasks))
	for _, task := range tasks {
		go func() {
			defer wg.Done()
			task()
		}()
	}
	wg.Wait()
}

// FetchAll runs every fetch and returns the first error; the group
// cancels the others' context on that error.
func FetchAll(ctx context.Context, fetches []func(context.Context) error) error {
	g, ctx := errgroup.WithContext(ctx)
	for _, fetch := range fetches {
		g.Go(func() error { return fetch(ctx) })
	}
	return g.Wait()
}
