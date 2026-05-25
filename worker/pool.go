package worker

import (
	"log"
	"sync"

	"taskframework/db"
)

// HandlerFunc is the function signature that processes a task.
// It receives the task payload and returns a result string or an error.
type HandlerFunc func(payload map[string]interface{}) (string, error)

// Pool manages a set of workers that pull tasks from a queue and process them.
type Pool struct {
	numWorkers int
	taskQueue  chan string // channel of task IDs
	db         *db.InMemoryDB
	handler    HandlerFunc
	wg         sync.WaitGroup
	quit       chan struct{}
}

// NewPool creates a new worker pool.
//   - numWorkers: number of concurrent goroutine workers
//   - queueSize: capacity of the internal task queue
//   - database: the in-memory DB instance for reading/updating tasks
//   - handler: the function each worker calls to process a task
func NewPool(numWorkers, queueSize int, database *db.InMemoryDB, handler HandlerFunc) *Pool {
	return &Pool{
		numWorkers: numWorkers,
		taskQueue:  make(chan string, queueSize),
		db:         database,
		handler:    handler,
		quit:       make(chan struct{}),
	}
}

// Start launches the worker goroutines.
func (p *Pool) Start() {
	// add workers to the wait group and start them
}

// Submit adds a task ID to the queue for processing.
// It blocks if the queue is full.
func (p *Pool) Submit(taskID string) {
	// your implementation here
}

// Stop signals all workers to finish and waits for them to exit.
func (p *Pool) Stop() {
	close(p.quit)
	p.wg.Wait()
	log.Println("worker pool stopped")
}

func (p *Pool) worker(id int) {
	// your implementation here
}

func (p *Pool) processTask(workerID int, taskID string) {
	// your implementation here
}
