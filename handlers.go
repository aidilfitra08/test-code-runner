package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ExecutionRequest represents code execution request
type ExecutionRequest struct {
	Code      string `json:"code" binding:"required"`
	Input     string `json:"input"`
	Language  string `json:"language"`
	TimeLimit int    `json:"time_limit"` // in seconds, default 5
}

// ExecutionResponse represents the response from code execution
type ExecutionResponse struct {
	ExecutionID   string  `json:"execution_id"`
	Status        string  `json:"status"` // queued, running, completed, error
	Output        string  `json:"output"`
	Error         string  `json:"error"`
	ExitCode      int     `json:"exit_code"`
	ExecutionTime float64 `json:"execution_time"` // in milliseconds
	QueuePosition int     `json:"queue_position,omitempty"`
}

// ExecutionStore stores execution results in memory
var (
	executionStore = make(map[string]*ExecutionResponse)
	storeMutex     sync.RWMutex
	jobQueue       *JobQueue
)

// InitializeQueue initializes the job queue
func InitializeQueue(workerCount int) {
	jobQueue = NewJobQueue(workerCount)
}

// submitJob is a generic code execution handler using job queue
func submitJob(c *gin.Context) {
	var req ExecutionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Default language
	if req.Language == "" {
		req.Language = "python"
	}

	executionID := uuid.New().String()
	response := &ExecutionResponse{
		ExecutionID: executionID,
		Status:      "queued",
	}

	// Store execution result
	storeMutex.Lock()
	executionStore[executionID] = response
	storeMutex.Unlock()

	// Create and submit job to queue
	job := &Job{
		ID:       executionID,
		Request:  &req,
		Response: response,
	}
	jobQueue.Submit(job)

	c.JSON(http.StatusAccepted, response)
}

// executeCode is a generic code execution handler
func executeCode(c *gin.Context) {
	submitJob(c)
}

// Language-specific handlers all use the same job queue system
func executePython(c *gin.Context) {
	submitJob(c)
}

func executeJavaScript(c *gin.Context) {
	submitJob(c)
}

func executeCpp(c *gin.Context) {
	submitJob(c)
}

func executeJava(c *gin.Context) {
	submitJob(c)
}

func executeGo(c *gin.Context) {
	submitJob(c)
}

// getExecutionResult retrieves execution results
func getExecutionResult(c *gin.Context) {
	executionID := c.Param("execution_id")

	storeMutex.RLock()
	result, exists := executionStore[executionID]
	storeMutex.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Execution not found"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// getQueueStatus returns current queue statistics
func getQueueStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"active_jobs":  jobQueue.GetActiveJobCount(),
		"queue_length": jobQueue.GetQueueLength(),
	})
}

// ExecutionWithValidation is like ExecutionResponse but with test case results
type ExecutionWithValidation struct {
	*ExecutionResponse
	TestCasesPassed int      `json:"testCasesPassed"`
	TestCasesFailed int      `json:"testCasesFailed"`
	TestDetails     []string `json:"testDetails,omitempty"`
}

// submitJobWithValidation submits a job and optionally validates against test cases
func submitJobWithValidation(c *gin.Context) {
	var req struct {
		*ExecutionRequest
		ProblemID string `json:"problemId"` // Problem ID for test case validation
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Default language
	if req.ExecutionRequest.Language == "" {
		req.ExecutionRequest.Language = "python"
	}

	executionID := uuid.New().String()
	response := &ExecutionResponse{
		ExecutionID: executionID,
		Status:      "queued",
	}

	// Store execution result
	storeMutex.Lock()
	executionStore[executionID] = response
	storeMutex.Unlock()

	// Create and submit job to queue
	job := &Job{
		ID:       executionID,
		Request:  req.ExecutionRequest,
		Response: response,
	}
	jobQueue.Submit(job)

	c.JSON(http.StatusAccepted, response)
}

// validateSolution validates code output against test cases
func validateSolution(c *gin.Context) {
	var req struct {
		ExecutionID string `json:"executionId" binding:"required"`
		ProblemID   string `json:"problemId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get execution result
	storeMutex.RLock()
	execResult, exists := executionStore[req.ExecutionID]
	storeMutex.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Execution not found"})
		return
	}

	if execResult.Status != "completed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Execution not completed yet"})
		return
	}

	// Validate against test cases
	passed, failed, details := ValidateTestCases(req.ProblemID, execResult.Output)

	result := &ExecutionWithValidation{
		ExecutionResponse: execResult,
		TestCasesPassed:   passed,
		TestCasesFailed:   failed,
		TestDetails:       details,
	}

	c.JSON(http.StatusOK, result)
}
