package main

import (
	"sync"
)

// Job represents a code execution job in the queue
type Job struct {
	ID       string
	Request  *ExecutionRequest
	Response *ExecutionResponse
}

// JobQueue manages concurrent job execution with a worker pool
type JobQueue struct {
	jobs        chan *Job
	workerCount int
	wg          sync.WaitGroup
	stopChan    chan struct{}
	activeMutex sync.RWMutex
	activeJobs  map[string]bool
}

// NewJobQueue creates a new job queue with specified worker count
func NewJobQueue(workerCount int) *JobQueue {
	jq := &JobQueue{
		jobs:        make(chan *Job, 100), // Buffered channel for 100 jobs
		workerCount: workerCount,
		stopChan:    make(chan struct{}),
		activeJobs:  make(map[string]bool),
	}

	// Start workers
	for i := 0; i < workerCount; i++ {
		jq.wg.Add(1)
		go jq.worker()
	}

	return jq
}

// Submit adds a job to the queue
func (jq *JobQueue) Submit(job *Job) {
	jq.activeMutex.Lock()
	jq.activeJobs[job.ID] = true
	jq.activeMutex.Unlock()

	select {
	case jq.jobs <- job:
	case <-jq.stopChan:
	}
}

// worker processes jobs from the queue
func (jq *JobQueue) worker() {
	defer jq.wg.Done()

	for {
		select {
		case job := <-jq.jobs:
			if job == nil {
				return
			}
			jq.executeJob(job)
		case <-jq.stopChan:
			return
		}
	}
}

// executeJob runs a single job
func (jq *JobQueue) executeJob(job *Job) {
	job.Response.Status = "running"

	// Execute code based on language using Docker
	switch job.Request.Language {
	case "python":
		ExecuteInDocker(job.Request, job.Response, "python:3.11-slim")
	case "javascript":
		ExecuteInDocker(job.Request, job.Response, "node:20-alpine")
	case "go":
		ExecuteInDocker(job.Request, job.Response, "golang:1.21-alpine")
	case "cpp":
		ExecuteInDocker(job.Request, job.Response, "gcc:latest")
	case "java":
		ExecuteInDocker(job.Request, job.Response, "openjdk:17-slim")
	default:
		ExecuteInDocker(job.Request, job.Response, "python:3.11-slim")
	}

	job.Response.Status = "completed"

	// Update execution store
	storeMutex.Lock()
	executionStore[job.ID] = job.Response
	storeMutex.Unlock()

	// Mark job as completed
	jq.activeMutex.Lock()
	delete(jq.activeJobs, job.ID)
	jq.activeMutex.Unlock()
}

// Stop gracefully stops the job queue
func (jq *JobQueue) Stop() {
	close(jq.stopChan)
	jq.wg.Wait()
}

// GetActiveJobCount returns the number of active jobs
func (jq *JobQueue) GetActiveJobCount() int {
	jq.activeMutex.RLock()
	defer jq.activeMutex.RUnlock()
	return len(jq.activeJobs)
}

// GetQueueLength returns the number of jobs in queue
func (jq *JobQueue) GetQueueLength() int {
	return len(jq.jobs)
}
