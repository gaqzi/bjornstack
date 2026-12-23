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

// go statements counted on a WaitGroup with Add and Done.

func countedLocal() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

type Counted struct {
	wg sync.WaitGroup
}

func (c *Counted) Start() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		work()
	}()
}

func (c *Counted) Close() {
	c.wg.Wait()
}

func (c *Counted) Run() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		work()
	}()
	c.wg.Wait()
}

func countedWithArgs() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func(n int, f func()) {
		defer wg.Done()
		f()
	}(1, work)
	wg.Wait()
}

func countedParenthesized() {
	var wg sync.WaitGroup
	wg.Add(1)
	go (func() {
		defer wg.Done()
		work()
	})()
	wg.Wait()
}

func countedPointer() {
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

func countedPointerParam(wg *sync.WaitGroup) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

func countedLoop() {
	var wg sync.WaitGroup
	wg.Add(3)
	for range 3 {
		go func() {
			defer wg.Done()
			work()
		}()
	}
	wg.Wait()
}

func countedOnSecondDeferred() {
	var wg, other sync.WaitGroup
	wg.Add(1)
	other.Add(1)
	go func() {
		defer other.Done()
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

func countedOnFirstDeferred() {
	var wg, other sync.WaitGroup
	wg.Add(1)
	other.Add(1)
	go func() {
		defer wg.Done()
		defer other.Done()
		work()
	}()
	wg.Wait()
}

func notAdded() {
	var wg sync.WaitGroup
	go func() { // want `bare go statement`
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

func addedAfter() {
	var wg sync.WaitGroup
	go func() { // want `bare go statement`
		defer wg.Done()
		work()
	}()
	wg.Add(1)
	wg.Wait()
}

func addedInTheLiteral() {
	var wg sync.WaitGroup
	go func() { // want `bare go statement`
		wg.Add(1)
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

func addedOnAnother() {
	var wg, other sync.WaitGroup
	other.Add(1)
	go func() { // want `bare go statement`
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

type AddedElsewhere struct {
	wg sync.WaitGroup
}

func (a *AddedElsewhere) Grow() {
	a.wg.Add(1)
}

func (a *AddedElsewhere) Start() {
	go func() { // want `bare go statement`
		defer a.wg.Done()
		work()
	}()
}

func (a *AddedElsewhere) Close() {
	a.wg.Wait()
}

func neverDone() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // want `bare go statement`
		work()
	}()
	wg.Wait()
}

func doneNotDeferred() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // want `bare go statement`
		work()
		wg.Done()
	}()
	wg.Wait()
}

func doneInDeferredLiteral() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // want `bare go statement`
		defer func() { wg.Done() }()
		work()
	}()
	wg.Wait()
}

func doneDeferredInCalledLiteral() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // want `bare go statement`
		func() {
			defer wg.Done()
			work()
		}()
	}()
	wg.Wait()
}

func deferredNotDone() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // want `bare go statement`
		defer wg.Add(-1)
		work()
	}()
	wg.Wait()
}

func doneOnAnother() {
	var wg, other sync.WaitGroup
	wg.Add(1)
	go func() { // want `bare go statement`
		defer other.Done()
		work()
	}()
	wg.Wait()
}

func addedNeverWaited() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // want `bare go statement`
		defer wg.Done()
		work()
	}()
}

func addedWaitsOnAnother() {
	var wg, other sync.WaitGroup
	wg.Add(1)
	go func() { // want `bare go statement`
		defer wg.Done()
		work()
	}()
	other.Wait()
}

type CountedStopped struct {
	wg sync.WaitGroup
}

func (c *CountedStopped) Start() {
	c.wg.Add(1)
	go func() { // want `bare go statement`
		defer c.wg.Done()
		work()
	}()
}

func (c *CountedStopped) Stop() {
	c.wg.Wait()
}

type CountedByOther struct {
	wg sync.WaitGroup
}

func (c *CountedByOther) Start() {
	c.wg.Add(1)
	go func() { // want `bare go statement`
		defer c.wg.Done()
		work()
	}()
}

type OtherCloser struct {
	counted *CountedByOther
}

// Close is not the Close of the type that holds the group, but it is
// the only place the group is waited for.
func (o *OtherCloser) Close() {
	o.counted.wg.Wait()
}

var closedPkgGroup sync.WaitGroup

func countedPkgLevelWaitedInClose() {
	closedPkgGroup.Add(1)
	go func() { // want `bare go statement`
		defer closedPkgGroup.Done()
		work()
	}()
}

type PkgCloser struct{}

func (p *PkgCloser) Close() {
	closedPkgGroup.Wait()
}

func workDone(wg *sync.WaitGroup) {
	defer wg.Done()
	work()
}

func countedNamed() {
	var wg sync.WaitGroup
	wg.Add(1)
	go workDone(&wg) // want `bare go statement`
	wg.Wait()
}

func countedFuncVariable() {
	var wg sync.WaitGroup
	f := func() {
		defer wg.Done()
		work()
	}
	wg.Add(1)
	go f() // want `bare go statement`
	wg.Wait()
}

func wrap(f func()) func() { return f }

func countedReturnedFunc() {
	var wg sync.WaitGroup
	wg.Add(1)
	go wrap(func() { // want `bare go statement`
		defer wg.Done()
		work()
	})()
	wg.Wait()
}

func run(f func()) { f() }

func countedLiteralArgument() {
	var wg sync.WaitGroup
	wg.Add(1)
	go run(func() { // want `bare go statement`
		defer wg.Done()
		work()
	})
	wg.Wait()
}

type counter struct{}

func (c *counter) Add(int) {}

func (c *counter) Done() {}

func (c *counter) Wait() {}

func countedOnCustomType() {
	var c counter
	c.Add(1)
	go func() { // want `bare go statement`
		defer c.Done()
		work()
	}()
	c.Wait()
}

func countedUnnamed() {
	newGroup().Add(1)
	go func() { // want `bare go statement`
		defer newGroup().Done()
		work()
	}()
	newGroup().Wait()
}

func addedInEachLiteral() {
	var wg sync.WaitGroup
	go func() { // want `bare go statement`
		wg.Add(1)
		defer wg.Done()
		work()
	}()
	go func() { // want `bare go statement`
		wg.Add(1)
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

func addedOutsideNestedLiteral() {
	var wg sync.WaitGroup
	wg.Add(1)
	run(func() {
		go func() {
			defer wg.Done()
			work()
		}()
	})
	wg.Wait()
}

func addedInNestedLiteral() {
	var wg sync.WaitGroup
	run(func() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			work()
		}()
	})
	wg.Wait()
}

func errgroupLimited() {
	var g errgroup.Group
	g.SetLimit(2)
}

func addedAgainInNestedLiteral() {
	var wg sync.WaitGroup
	wg.Add(1)
	run(func() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			work()
		}()
	})
	go func() {
		defer wg.Done()
		work()
	}()
	wg.Wait()
}

func addedInEachLiteralInsideLiteral() {
	run(func() {
		var wg sync.WaitGroup
		go func() { // want `bare go statement`
			wg.Add(1)
			defer wg.Done()
			work()
		}()
		go func() { // want `bare go statement`
			wg.Add(1)
			defer wg.Done()
			work()
		}()
		wg.Wait()
	})
}
