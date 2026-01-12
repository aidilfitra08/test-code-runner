package main

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all environment-based configuration
type Config struct {
	// Resource limits
	MemoryLimit    string // Docker memory limit (e.g., "128m")
	MemorySwap     string // Docker memory swap limit
	CPULimit       string // Docker CPU limit (e.g., "0.25")
	PidsLimit      int64  // Max processes per container
	DefaultTimeout int    // Default execution timeout in seconds

	// Queue settings
	WorkerCount int // Number of concurrent workers
	QueueSize   int // Max jobs in queue buffer
}

// LoadConfig loads configuration from .env file and environment variables
func LoadConfig() *Config {
	// Load .env file if it exists (doesn't fail if missing)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables and defaults")
	}

	cfg := &Config{
		// Resource limits - defaults optimized for HackerRank-like problems
		MemoryLimit: getEnv("MEMORY_LIMIT", "128m"),
		MemorySwap:  getEnv("MEMORY_SWAP", "128m"),
		CPULimit:    getEnv("CPU_LIMIT", "0.25"),
		// Increase default process/thread limit to support Go runtime
		PidsLimit:      int64(getEnvInt("PIDS_LIMIT", 256)),
		DefaultTimeout: getEnvInt("DEFAULT_TIMEOUT", 5),

		// Queue settings
		WorkerCount: getEnvInt("WORKER_COUNT", 5),
		QueueSize:   getEnvInt("QUEUE_SIZE", 100),
	}

	return cfg
}

// getEnv gets environment variable or returns default
func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}

// getEnvInt gets environment variable as int or returns default
func getEnvInt(key string, defaultVal int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultVal
}
