package main

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ExecuteInDocker runs code inside a Docker container for sandboxing
func ExecuteInDocker(req *ExecutionRequest, resp *ExecutionResponse, imageID string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(getTimeLimit(req))*time.Second)
	defer cancel()

	// Prepare code based on language
	var cmd string

	switch req.Language {
	case "python":
		cmd = fmt.Sprintf(`echo "%s" | python -c "import sys; exec(sys.stdin.read())"`, escapeCommand(req.Code))
	case "javascript":
		cmd = fmt.Sprintf(`node -e "%s"`, escapeCommand(req.Code))
	case "go":
		// Write code to a file and run without module checks for speed
		cmd = fmt.Sprintf(`echo "%s" > /tmp/main.go && GO111MODULE=off GOPROXY=off go run /tmp/main.go`, escapeCommand(req.Code))
	case "cpp":
		cmd = fmt.Sprintf(`echo "%s" | g++ -x c++ -o /tmp/program - && /tmp/program`, escapeCommand(req.Code))
	case "java":
		cmd = fmt.Sprintf(`echo "%s" > Main.java && javac Main.java && java Main`, escapeCommand(req.Code))
	default:
		cmd = fmt.Sprintf(`echo "%s" | python -c "import sys; exec(sys.stdin.read())"`, escapeCommand(req.Code))
	}

	// Build docker run command with resource limits from config
	// Go and Java need more memory for compilation
	memLimit := appConfig.MemoryLimit
	memSwap := appConfig.MemorySwap
	if req.Language == "go" || req.Language == "java" || req.Language == "cpp" {
		memLimit = "512m"
		memSwap = "512m"
	}

	dockerCmd := exec.CommandContext(ctx, "docker", "run",
		"--rm",
		"--network", "none", // Disable network access for security
		fmt.Sprintf("--memory=%s", memLimit),
		fmt.Sprintf("--memory-swap=%s", memSwap),
		fmt.Sprintf("--cpus=%s", appConfig.CPULimit),
		fmt.Sprintf("--pids-limit=%d", appConfig.PidsLimit),
		imageID,
		"sh", "-c", cmd,
	)

	// Set up I/O
	var stdout, stderr bytes.Buffer
	dockerCmd.Stdout = &stdout
	dockerCmd.Stderr = &stderr

	if req.Input != "" {
		dockerCmd.Stdin = strings.NewReader(req.Input)
	}

	startTime := time.Now()
	err := dockerCmd.Run()
	executionTime := time.Since(startTime)
	resp.ExecutionTime = executionTime.Seconds() * 1000

	// Handle output
	resp.Output = stdout.String()
	if stderr.String() != "" {
		resp.Error = stderr.String()
	}

	// Handle errors
	if ctx.Err() == context.DeadlineExceeded {
		resp.Error = "Execution timeout"
		resp.ExitCode = 124
	} else if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			resp.ExitCode = exitErr.ExitCode()
		} else {
			resp.ExitCode = 1
		}
		if resp.Error == "" {
			resp.Error = err.Error()
		}
	}
}

// getTimeLimit returns the time limit in seconds
func getTimeLimit(req *ExecutionRequest) int {
	if req.TimeLimit <= 0 {
		// Go needs more time due to compilation
		if req.Language == "go" || req.Language == "java" {
			return 15 // default 15 seconds for compiled languages
		}
		return 5 // default 5 seconds for interpreted languages
	}
	return req.TimeLimit
}

// escapeCommand escapes code for shell execution
func escapeCommand(code string) string {
	// Simple escaping for double-quoted strings
	return strings.ReplaceAll(code, `"`, `\"`)
}
