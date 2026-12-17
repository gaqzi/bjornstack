// Rule: go fix modernizer "waitgroupgo". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

import "sync"

// Run starts f with Add/Done instead of wg.Go.
func Run(f func()) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		f()
	}()
	wg.Wait()
}
