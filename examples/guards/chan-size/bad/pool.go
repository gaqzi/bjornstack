// Package bad breaks languages/go.md chan-size (catalog row
// b-chan-size, docs/guards/go-catalog.md): its channels have large
// buffers and nothing says why, so a slow consumer shows up as a stall
// under load instead of as backpressure on the first send.
package bad

// Job is one unit of work.
type Job struct{ ID int }

// Pool runs jobs on a fixed number of workers.
type Pool struct {
	jobs    chan Job
	results chan int
}

// NewPool starts n workers.
func NewPool(n int) *Pool {
	p := &Pool{
		jobs:    make(chan Job, 1000),
		results: make(chan int, n*10),
	}
	for range n {
		go p.work()
	}
	return p
}

func (p *Pool) work() {
	for job := range p.jobs {
		p.results <- job.ID
	}
}
