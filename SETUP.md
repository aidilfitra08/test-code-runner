# Setup & Testing Guide

## Project Structure

✅ **main.go** - Server setup with job queue initialization
✅ **handlers.go** - HTTP request handlers
✅ **queue.go** - Job queue with worker pool pattern
✅ **docker.go** - Docker execution via CLI
✅ **Dockerfile** - Multi-language runtime container
✅ **docker-compose.yml** - Full stack deployment
✅ **code-runner.exe** - Compiled binary (ready to run)

## Quick Start

### Option 1: Run Locally (Requires Docker daemon on Windows)

```bash
# Ensure Docker Desktop is running
code-runner.exe
# Server starts on http://localhost:8080
```

### Option 2: Run with Docker Compose

```bash
docker-compose up --build
# Server accessible on http://localhost:8080
```

## Testing the API

### Test Health Check

```bash
curl http://localhost:8080/health
```

### Test Queue Status

```bash
curl http://localhost:8080/queue/status
```

### Test Python Execution

```bash
curl -X POST http://localhost:8080/execute/python \
  -H "Content-Type: application/json" \
  -d '{
    "code": "print(\"Hello from Docker!\")",
    "timeLimit": 5
  }'
```

### Test JavaScript Execution

```bash
curl -X POST http://localhost:8080/execute/javascript \
  -H "Content-Type: application/json" \
  -d '{
    "code": "console.log(\"Hello from Docker!\")",
    "timeLimit": 5
  }'
```

### Test Go Execution

```bash
curl -X POST http://localhost:8080/execute/go \
  -H "Content-Type: application/json" \
  -d '{
    "code": "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"Hello from Docker!\") }",
    "timeLimit": 5
  }'
```

### Test C++ Execution

```bash
curl -X POST http://localhost:8080/execute/cpp \
  -H "Content-Type: application/json" \
  -d '{
    "code": "#include <iostream>\nusing namespace std;\nint main() { cout << \"Hello from Docker!\" << endl; return 0; }",
    "timeLimit": 5
  }'
```

### Test Java Execution

```bash
curl -X POST http://localhost:8080/execute/java \
  -H "Content-Type: application/json" \
  -d '{
    "code": "public class Main { public static void main(String[] args) { System.out.println(\"Hello from Docker!\"); } }",
    "timeLimit": 5
  }'
```

## Key Features Implemented

✅ **Docker Sandboxing**

- All code runs in isolated containers
- 512MB memory limit per execution
- CPU quota: 0.5 cores max
- Max 10 processes per container
- Auto-cleanup of containers

✅ **Job Queue System**

- 5 concurrent workers (configurable)
- 100-job buffered queue
- Thread-safe execution tracking
- Queue status monitoring endpoint

✅ **Multi-Language Support**

- Python 3.11
- Node.js 20
- Go 1.21
- GCC/G++ (C++)
- OpenJDK 17 (Java)

✅ **Configurable Execution**

- Custom time limits (default 5 seconds)
- Input/output support
- Exit code tracking
- Execution time metrics

## Architecture Overview

**Request Flow:**

1. HTTP request arrives at handler
2. Job created and submitted to queue
3. Worker picks up job from queue
4. Job executes in Docker container
5. Results stored in execution store
6. Client polls or receives results

**Resource Management:**

- Queue: Buffered channel (100 jobs)
- Workers: Configurable pool (default 5)
- Memory: Per-container limits enforced by Docker
- Timeout: Context-based cancellation

## Configuration

To change worker count, edit `main.go`:

```go
InitializeQueue(5) // Change to desired number
```

To adjust Docker resource limits, edit `docker.go`:

```go
"--memory=512m",      // Memory limit
"--cpus=0.5",         // CPU cores
"--pids-limit=10",    // Max processes
```

## Troubleshooting

**"Docker client error"**

- Ensure Docker daemon is running
- On Windows, start Docker Desktop

**"Execution timeout"**

- Code took longer than timeLimit
- Default is 5 seconds
- Increase timeLimit in request

**"Container not found"**

- Required Docker image may not be installed
- Docker daemon may be offline
- Check Docker with: `docker ps`

## Security Notes

✅ Code runs in isolated Docker containers
✅ No access to host filesystem
✅ Network isolation enforced
✅ Resource limits prevent DoS
✅ Automatic cleanup of containers
✅ Memory and CPU quotas applied
✅ Process limits enforced

⚠️ For production deployment:

- Add authentication/authorization
- Implement rate limiting
- Add request validation
- Monitor resource usage
- Use private Docker registry
- Implement audit logging
