package handlers

import (
	"pedagio/pkg/buffer"
	"pedagio/pkg/validator"
	"runtime"
	"sync"
)

// Job represents a validation job to be processed
type Job struct {
	Request  buffer.Request
	ResultCh chan validator.Result
}

// WorkerPool manages a pool of workers for processing validation jobs
type WorkerPool struct {
	jobQueue  chan Job
	workerWg  sync.WaitGroup
	validator *validator.Validator
	numWorkers int
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(v *validator.Validator, queueSize int) *WorkerPool {
	// Use NumCPU * 2 as a good default for I/O bound work
	numWorkers := runtime.NumCPU() * 2
	if numWorkers < 4 {
		numWorkers = 4
	}

	pool := &WorkerPool{
		jobQueue:   make(chan Job, queueSize),
		validator:  v,
		numWorkers: numWorkers,
	}

	// Start workers
	for i := 0; i < numWorkers; i++ {
		pool.workerWg.Add(1)
		go pool.worker(i)
	}

	return pool
}

// worker processes jobs from the queue
func (wp *WorkerPool) worker(id int) {
	defer wp.workerWg.Done()

	for job := range wp.jobQueue {
		// Process the validation
		result := wp.validator.Validate(job.Request)

		// Send result back
		select {
		case job.ResultCh <- result:
		default:
			// Channel closed or not ready, skip
		}
	}
}

// Submit submits a job to the worker pool
func (wp *WorkerPool) Submit(req buffer.Request) validator.Result {
	resultCh := make(chan validator.Result, 1)

	job := Job{
		Request:  req,
		ResultCh: resultCh,
	}

	// Non-blocking send with fallback to synchronous processing
	select {
	case wp.jobQueue <- job:
		// Job queued successfully, wait for result
		result := <-resultCh
		close(resultCh)
		return result
	default:
		// Queue full, process synchronously to avoid blocking
		close(resultCh)
		return wp.validator.Validate(req)
	}
}

// Stop gracefully shuts down the worker pool
func (wp *WorkerPool) Stop() {
	close(wp.jobQueue)
	wp.workerWg.Wait()
}

// Stats returns pool statistics
func (wp *WorkerPool) Stats() map[string]interface{} {
	return map[string]interface{}{
		"workers":     wp.numWorkers,
		"queue_size":  cap(wp.jobQueue),
		"queue_depth": len(wp.jobQueue),
	}
}
