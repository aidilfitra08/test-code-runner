# HackerRank Code Runner

A secure, containerized code runner server built with Go and Gin framework. Uses Docker for sandboxing code execution with a job queue system for managing concurrent submissions.

## Features (Complete Feature List)

- **Docker Sandboxing**: All code execution runs in isolated Docker containers for maximum security
- **Multi-language support**: Python, JavaScript (Node.js), Go, C++, Java
- **Job Queue System**: Worker pool architecture with configurable concurrent workers (default: 5)
- **Resource Limits**: CPU and memory restrictions enforced at the container level
- **Async execution**: Non-blocking code execution with UUID-based execution tracking
- **Timeout control**: Configurable time limits per execution (default: 5 seconds)
- **Queue Status**: Monitor active jobs and queue length
- **RESTful API**: Clean API endpoints for all operations
- **✨ Test Case Validation**: Automatic solution validation against predefined test cases (No DB needed!)
- **In-memory Test Storage**: Fast, thread-safe test case management
- **FizzBuzz & Hello World**: Built-in example problems with test cases

## Requirements

### Local Development

- Go 1.21+
- Docker daemon running locally
- Docker CLI installed

### Docker

The application runs everything in Docker containers, so the only requirement is:

- Docker
- Docker Compose

## Quick Start

### Option 1: Local Development (Requires Docker daemon)

1. Install dependencies:

```bash
go mod download
```

2. Run the server:

```bash
go run .
```

The server will start on `http://localhost:8080`

### Option 2: Docker Compose (Recommended)

```bash
docker-compose up --build
```

## API Endpoints

### Health Check

```
GET /health
```

### Queue Status

```
GET /queue/status
```

Returns current queue information:

```json
{
  "activeJobs": 2,
  "queueLength": 5
}
```

### Execute Code (Generic)

```
POST /execute
Content-Type: application/json

{
  "code": "print('Hello World')",
  "input": "",
  "language": "python",
  "timeLimit": 5
}
```

### Language-Specific Endpoints

```
POST /execute/python
POST /execute/javascript
POST /execute/go
POST /execute/cpp
POST /execute/java
```

### Submit Code with Test Validation

```
POST /submit
Content-Type: application/json

{
  "code": "your code here",
  "language": "python",
  "problemId": "fizzbuzz",
  "input": "15"
}
```

### Validate Solution Against Test Cases

```
POST /validate
Content-Type: application/json

{
  "executionId": "uuid-from-submit",
  "problemId": "fizzbuzz"
}
```

Returns testCasesPassed, testCasesFailed, and testDetails.

### Get Execution Result

```
GET /result/{executionID}
```

## Request Format

```json
{
  "code": "// Your code here",
  "input": "optional stdin input",
  "language": "python",
  "timeLimit": 5
}
```

## Response Format

```json
{
  "executionID": "uuid",
  "status": "queued|running|completed",
  "output": "program output",
  "error": "error message if any",
  "exitCode": 0,
  "executionTime": 123.45
}
```

## Example Usage

### Python

```bash
curl -X POST http://localhost:8080/execute/python \
  -H "Content-Type: application/json" \
  -d '{
    "code": "name = input()\nprint(f\"Hello, {name}!\")",
    "input": "World",
    "timeLimit": 5
  }'
```

### JavaScript (Node.js)

```bash
curl -X POST http://localhost:8080/execute/javascript \
  -H "Content-Type: application/json" \
  -d '{
    "code": "console.log(\"Hello World\")",
    "timeLimit": 5
  }'
```

### Go

```bash
curl -X POST http://localhost:8080/execute/go \
  -H "Content-Type: application/json" \
  -d '{
    "code": "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"Hello World\") }",
    "timeLimit": 5
  }'
```

### C++

```bash
curl -X POST http://localhost:8080/execute/cpp \
  -H "Content-Type: application/json" \
  -d '{
    "code": "#include <iostream>\nusing namespace std;\nint main() {\n  cout << \"Hello World\" << endl;\n  return 0;\n}",
    "timeLimit": 5
  }'
```

### Java

```bash
curl -X POST http://localhost:8080/execute/java \
  -H "Content-Type: application/json" \
  -d '{
    "code": "public class Main { public static void main(String[] args) { System.out.println(\"Hello World\"); } }",
    "timeLimit": 5
  }'
```

## Architecture

- **main.go**: Server setup, routing, and queue initialization
- **handlers.go**: HTTP request handlers and job submission
- **queue.go**: Job queue management with worker pool pattern
- **docker.go**: Docker container execution with resource limits
- **Dockerfile**: Container image with all language runtimes
- **docker-compose.yml**: Docker Compose configuration

## Key Features

1. **Docker Sandboxing**: Code runs in isolated containers with:

   - 512MB memory limit
   - CPU quota enforcement
   - Process limit (max 10 processes)
   - Clean container cleanup after execution

2. **Job Queue System**:

   - Worker pool architecture (5 workers by default)
   - Buffered job queue (100 jobs)
   - Thread-safe execution tracking

3. **Multi-language Support**:

   - Python 3.11
   - Node.js 20
   - Go 1.21
   - GCC (C++)
   - OpenJDK 17 (Java)

4. **Error Handling**:
   - Compilation error detection
   - Runtime error capture
   - Timeout handling (exit code 124)
   - Resource limit violations

## Docker Containers Used

Each language execution uses a lightweight Docker image:

- `python:3.11-slim` - Python execution
- `node:20-alpine` - JavaScript/Node.js
- `golang:1.21-alpine` - Go execution
- `gcc:latest` - C++ compilation and execution
- `openjdk:17-slim` - Java compilation and execution

## Security Features

✅ **Isolated Execution**: Each submission runs in its own Docker container  
✅ **Resource Limits**: CPU and memory constraints enforced  
✅ **Process Limits**: Maximum 10 processes per container  
✅ **Auto Cleanup**: Containers are automatically removed after execution  
✅ **No Host Access**: Code cannot access the host filesystem  
✅ **Network Isolation**: Containers are network isolated

## Performance

- Configurable worker pool (default: 5 concurrent executions)
- Job queue with 100-job buffer
- Average container startup time: ~500ms
- Typical code execution: 10-100ms

## Future Enhancements

- [ ] Database storage for execution history
- [ ] WebSocket support for real-time execution updates
- [ ] Advanced metrics and analytics
- [ ] Execution time and resource usage tracking
- [ ] Custom Docker image support
- [ ] Rate limiting and quota management
- [ ] Authentication and authorization
- [ ] Batch execution support
