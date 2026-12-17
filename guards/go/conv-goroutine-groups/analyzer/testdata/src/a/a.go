package a

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

func work() {}

func workErr() error { return nil }

func bare() {
	go work() // want `bare go statement`
}

func bareWithDone() {
	done := make(chan struct{})
	go func() { // want `bare go statement`
		defer close(done)
		work()
	}()
	<-done
}

func waitedLocal() {
	var wg sync.WaitGroup
	wg.Go(work)
	wg.Wait()
}

func notWaitedLocal() {
	var wg sync.WaitGroup
	wg.Go(work) // want `goroutine started on wg with no wg.Wait`
}

func waitsOnAnother() {
	var wg, other sync.WaitGroup
	wg.Go(work) // want `goroutine started on wg with no wg.Wait`
	other.Wait()
}

func waitedInLiteral() {
	var wg sync.WaitGroup
	wg.Go(work)
	defer func() { wg.Wait() }()
}

func throughPointer() {
	var wg sync.WaitGroup
	p := &wg
	p.Go(work) // want `goroutine started on p with no p.Wait`
	wg.Wait()
}

func addressOf() {
	var wg sync.WaitGroup
	(&wg).Go(work)
	wg.Wait()
}

func param(wg *sync.WaitGroup) {
	wg.Go(work) // want `goroutine started on wg with no wg.Wait`
}

func errgroupWaited(ctx context.Context) error {
	g, _ := errgroup.WithContext(ctx)
	g.Go(workErr)
	g.TryGo(workErr)
	return g.Wait()
}

func errgroupNotWaited() {
	var g errgroup.Group
	g.Go(workErr)    // want `goroutine started on g with no g.Wait`
	g.TryGo(workErr) // want `goroutine started on g with no g.Wait`
}

func newGroup() *sync.WaitGroup { return &sync.WaitGroup{} }

func unnamed() {
	newGroup().Go(work) // want `Go on a group this function cannot name`
}

type Worker struct {
	wg     sync.WaitGroup
	cancel context.CancelFunc
}

func (w *Worker) Start() {
	w.wg.Go(work)
}

func (w *Worker) Close() {
	w.cancel()
	w.wg.Wait()
}

type Leaky struct {
	wg sync.WaitGroup
}

func (l *Leaky) Start() {
	l.wg.Go(work) // want `goroutine started on wg with no wg.Wait`
}

func (l *Leaky) Close() {}

type NoClose struct {
	wg sync.WaitGroup
}

func (n *NoClose) Start() {
	n.wg.Go(work) // want `goroutine started on wg with no wg.Wait`
}

func (n *NoClose) Stop() {
	n.wg.Wait()
}

var pkgGroup sync.WaitGroup

func pkgLevelWaited() {
	pkgGroup.Go(work)
	pkgGroup.Wait()
}
