// Package good keeps languages/go.md chan-size (catalog row b-chan-size,
// docs/guards/go-catalog.md): the job channel is unbuffered, so a
// submitter waits for a free worker, and the one buffered channel says
// how its size was chosen and what its writers do when it is full.
package good

// Job is one unit of work.
type Job struct{ ID int }

// Pool runs jobs on a fixed number of workers.
type Pool struct {
	jobs    chan Job
	results chan int
	done    chan struct{}
}

// NewPool starts n workers.
func NewPool(n int) *Pool {
	p := &Pool{
		jobs: make(chan Job),
		// One slot per worker: a worker sends at most one result before
		// it takes the next job, so the buffer holds at most n values and
		// a send blocks only while every worker waits on a slow reader.
		results: make(chan int, n),
		done:    make(chan struct{}, 1),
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
