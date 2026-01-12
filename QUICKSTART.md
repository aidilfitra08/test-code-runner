# Quick Reference

## Start Server

```bash
# Windows - Direct
code-runner.exe

# Docker Compose
docker-compose up --build

# From source
go run .
```

Server runs on: **http://localhost:8080**

## Example Requests

### Python

```bash
curl -X POST http://localhost:8080/execute/python \
  -H "Content-Type: application/json" \
  -d '{"code":"print(2+2)","timeLimit":5}'
```

### JavaScript

```bash
curl -X POST http://localhost:8080/execute/javascript \
  -H "Content-Type: application/json" \
  -d '{"code":"console.log(2+2)","timeLimit":5}'
```

### Go

```bash
curl -X POST http://localhost:8080/execute/go \
  -H "Content-Type: application/json" \
  -d '{"code":"package main\nimport \"fmt\"\nfunc main(){fmt.Println(2+2)}","timeLimit":5}'
```

### C++

```bash
curl -X POST http://localhost:8080/execute/cpp \
  -H "Content-Type: application/json" \
  -d '{"code":"#include<iostream>\nusing namespace std;\nint main(){cout<<2+2<<endl;return 0;}","timeLimit":5}'
```

### Java

```bash
curl -X POST http://localhost:8080/execute/java \
  -H "Content-Type: application/json" \
  -d '{"code":"public class Main{public static void main(String[] a){System.out.println(2+2);}}","timeLimit":5}'
```

## Get Results

After submitting code, use the returned `executionID`:

```bash
curl http://localhost:8080/result/{executionID}
```

Response example:

```json
{
  "executionID": "abc123",
  "status": "completed",
  "output": "4\n",
  "error": "",
  "exitCode": 0,
  "executionTime": 234.5
}
```

## Monitor Queue

```bash
curl http://localhost:8080/queue/status
```

Response:

```json
{
  "activeJobs": 2,
  "queueLength": 5
}
```

## Request Format

```json
{
  "code": "your code here",
  "input": "optional stdin input",
  "language": "python",
  "timeLimit": 5
}
```

**Fields:**

- `code` (required): The code to execute
- `input` (optional): Stdin data for the code
- `language` (optional): python, javascript, go, cpp, java (default: python)
- `timeLimit` (optional): Seconds before timeout (default: 5)

## Status Values

- `queued` - Waiting in job queue
- `running` - Currently executing
- `completed` - Finished (check exitCode and output)

## Environment Setup

**Supported Languages:**

- Python 3.11
- Node.js 20
- Go 1.21
- GCC/G++ (C++)
- OpenJDK 17 (Java)

**Resource Limits:**

- Memory: 512 MB per execution
- CPU: 0.5 cores max
- Processes: Max 10
- Timeout: Configurable (default 5s)

## Features

✅ Docker sandboxed execution
✅ Job queue with worker pool
✅ Multiple language support
✅ Configurable timeouts
✅ Resource limiting
✅ Exit code tracking
✅ Execution metrics
✅ Queue monitoring

## Files

- `main.go` - Server & routing
- `handlers.go` - HTTP handlers
- `queue.go` - Job queue
- `docker.go` - Docker execution
- `README.md` - Full docs
- `SETUP.md` - Setup guide
- `IMPLEMENTATION.md` - Architecture details
