package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

var appConfig *Config

func main() {
	// Load configuration from environment variables
	appConfig = LoadConfig()

	log.Printf("Config loaded: Memory=%s, CPU=%s, Workers=%d, Timeout=%ds",
		appConfig.MemoryLimit, appConfig.CPULimit, appConfig.WorkerCount, appConfig.DefaultTimeout)

	// Initialize job queue with configured worker count
	InitializeQueue(appConfig.WorkerCount)
	defer jobQueue.Stop()

	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	// Queue status
	router.GET("/queue/status", getQueueStatus)

	// Code execution endpoints
	router.POST("/execute", executeCode)
	router.POST("/execute/python", executePython)
	router.POST("/execute/javascript", executeJavaScript)
	router.POST("/execute/cpp", executeCpp)
	router.POST("/execute/java", executeJava)
	router.POST("/execute/go", executeGo)

	// Problem submission with test case validation
	router.POST("/submit", submitJobWithValidation)
	router.POST("/validate", validateSolution)

	// Test results
	router.GET("/result/:execution_id", getExecutionResult)

	log.Println("Server running on :8080")
	router.Run(":8080")
}
