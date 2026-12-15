// Package bad breaks v-goroutine-groups (docs/guards/go-catalog.md,
// "Conventions that unlock guards"; row c-goroutines-lifetime, the wait
// half).
package bad

import (
	"context"
	"sync"
	"time"
)

// Drainer empties a queue in the background.
type Drainer struct {
	queue chan string
	wg    sync.WaitGroup
	done  chan struct{}
}

// NewDrainer starts the drain loop. Breaks v-goroutine-groups: a bare
// go statement. It follows languages/go.md goroutines, which accepts a
// done channel the goroutine closes for one goroutine; the convention
// drops that option, so this compliant code is flagged.
func NewDrainer(ctx context.Context) *Drainer {
	d := &Drainer{queue: make(chan string), done: make(chan struct{})}
	go func() {
		defer close(d.done)
		d.drain(ctx)
	}()
	return d
}

// Flush starts a second drain on the group. Breaks v-goroutine-groups:
// no Wait on d.wg in Flush, and Close does not wait for it.
func (d *Drainer) Flush(ctx context.Context) {
	d.wg.Go(func() { d.drain(ctx) })
}

// Close waits for the drain loop through its done channel only.
func (d *Drainer) Close() {
	close(d.queue)
	<-d.done
}

func (d *Drainer) drain(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-d.queue:
			if !ok {
				return
			}
		}
	}
}

// Warm fires a request and forgets it. Breaks v-goroutine-groups: a
// group with no Wait, so the goroutine outlives the call.
func Warm(fetch func()) {
	var wg sync.WaitGroup
	wg.Go(func() {
		time.Sleep(time.Millisecond)
		fetch()
	})
}
