# Architecture & System Design

## Complete System Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                    CLIENT (User/Browser)                         │
└─────────────────────────────────────────┬───────────────────────┘
                                         │ HTTP
                                         ▼
        ┌────────────────────────────────────────────────────────┐
        │              GO GIN HTTP SERVER (:8080)                 │
        ├────────────────────────────────────────────────────────┤
        │                                                          │
        │  /execute              ─┐                              │
        │  /submit               ─┼─→ handlers.go                │
        │  /validate             ─┤    (HTTP Endpoints)          │
        │  /queue/status         ─┘                              │
        │  /health                                               │
        │  /result/:executionID                                  │
        │                                                          │
        └─────────┬──────────────────────────────────────────────┘
                  │
                  ▼
        ┌────────────────────────────────────────────────────────┐
        │          JOB QUEUE & WORKER POOL (queue.go)             │
        ├────────────────────────────────────────────────────────┤
        │                                                          │
        │  Job Channel (100-size buffer)                         │
        │       ▲                                                 │
        │       │ Submit Job                                     │
        │       │                                                 │
        │  ┌────┴─────────────────────────────────────────────┐  │
        │  │  5 Concurrent Worker Goroutines                 │  │
        │  │  (Configurable via WORKER_COUNT env)            │  │
        │  │  - Worker 1 ──┐                                 │  │
        │  │  - Worker 2 ──┼─→ executeJob()                  │  │
        │  │  - Worker 3 ──┤   (Process jobs)                │  │
        │  │  - Worker 4 ──┤                                 │  │
        │  │  - Worker 5 ──┘                                 │  │
        │  └────┬─────────────────────────────────────────────┘  │
        │       │                                                 │
        │       ▼                                                 │
        │  Execution Store (map[string]*ExecutionResponse)       │
        │  Thread-safe with RWMutex                             │
        │                                                          │
        └────────┬──────────────────────────────────────────────┘
                 │
                 ▼
        ┌────────────────────────────────────────────────────────┐
        │         CODE EXECUTION ENGINE (docker.go)               │
        ├────────────────────────────────────────────────────────┤
        │                                                          │
        │  ExecuteInDocker(code, language, input, timeout)       │
        │      │                                                  │
        │      └─→ docker run [options]                          │
        │          - --rm (clean up)                             │
        │          - --memory=128m (MEMORY_LIMIT)                │
        │          - --cpus=0.25 (CPU_LIMIT)                     │
        │          - --pids-limit=256 (PIDS_LIMIT)               │
        │          - --timeout=5s (DEFAULT_TIMEOUT)              │
        │          - volume mount /tmp                           │
        │                                                          │
        └────────┬──────────────────────────────────────────────┘
                 │
                 ▼
        ┌────────────────────────────────────────────────────────┐
        │            DOCKER CONTAINERS (Isolated)                 │
        ├────────────────────────────────────────────────────────┤
        │                                                          │
        │  Alpine Linux + Language Runtimes:                     │
        │  - Python 3.x                                          │
        │  - Node.js 18.x                                        │
        │  - Go 1.21                                             │
        │  - GCC/G++ (C++)                                       │
        │  - OpenJDK (Java)                                      │
        │                                                          │
        │  [Isolated Filesystem]                                 │
        │  [Isolated Network]                                    │
        │  [Resource Limited]                                    │
        │                                                          │
        └────────────────────────────────────────────────────────┘
```

## Test Case Validation Flow

```
┌─────────────────────────────────────────────────────┐
│ User Submits Code Solution                           │
│ POST /submit { code, language, problemId, input }    │
└──────────────────┬──────────────────────────────────┘
                   │
                   ▼
        ┌──────────────────────────────┐
        │ submitJobWithValidation()    │
        │ (handlers.go)                │
        └──────────────────┬───────────┘
                           │
                           ▼
        ┌──────────────────────────────┐
        │ Create Job & Store Result    │
        │ ExecutionID = UUID            │
        │ Status = "queued"             │
        └──────────────────┬───────────┘
                           │
                           ▼
        ┌──────────────────────────────┐
        │ Submit to Job Queue           │
        │ (Non-blocking)                │
        └──────────────────┬───────────┘
                           │
                           ▼
        ┌──────────────────────────────┐
        │ Worker Processes Job          │
        │ 1. Execute in Docker          │
        │ 2. Capture output             │
        │ 3. Store in ExecutionResponse │
        │ 4. Status = "completed"       │
        └──────────────────┬───────────┘
                           │
                           ▼
        ┌──────────────────────────────────────────┐
        │ User Calls Validate Endpoint             │
        │ POST /validate { executionId, problemId} │
        └──────────────────┬───────────────────────┘
                           │
                           ▼
        ┌──────────────────────────────────────┐
        │ validateSolution() (handlers.go)      │
        │ 1. Retrieve execution result          │
        │ 2. Check status == "completed"        │
        └──────────────────┬───────────────────┘
                           │
                           ▼
        ┌──────────────────────────────────────────────┐
        │ ValidateTestCases() (testcases.go)           │
        │ 1. Get test cases for problemId              │
        │ 2. Loop through each test case              │
        │ 3. Compare output with expected output      │
        │ 4. Count passed/failed                      │
        │ 5. Build detail messages for failures       │
        └──────────────────┬──────────────────────────┘
                           │
                           ▼
        ┌──────────────────────────────────────────────┐
        │ Return ExecutionWithValidation               │
        │ {                                            │
        │   execution_id: "...",                       │
        │   status: "completed",                       │
        │   output: "...",                             │
        │   testCasesPassed: 3,                        │
        │   testCasesFailed: 0,                        │
        │   testDetails: []                            │
        │ }                                            │
        └──────────────────────────────────────────────┘
```

## Configuration System

```
┌─────────────────────────────────────────────────────┐
│  main.go: LoadConfig()                              │
└──────────────────┬──────────────────────────────────┘
                   │
                   ▼
        ┌──────────────────────────┐
        │ 1. Load .env file        │
        │    (godotenv package)    │
        └──────────────┬───────────┘
                       │
                       ▼
        ┌──────────────────────────┐
        │ 2. Read env variables    │
        │    Fallback to defaults  │
        └──────────────┬───────────┘
                       │
        ┌──────────────┴────────────┐
        │                           │
        ▼                           ▼
   ┌─────────────┐         ┌─────────────────┐
   │  .env file  │         │ Environment     │
   │ (optional)  │         │ Variables       │
   │ Precedence: │         │ (Docker/CI/CD)  │
   │ Highest     │         │ Precedence: Mid │
   └─────────────┘         └─────────────────┘
        │                           │
        └──────────────┬────────────┘
                       │
                       ▼
        ┌──────────────────────────┐
        │ Defaults (Lowest Priority)│
        │ Memory=128m              │
        │ CPU=0.25                 │
        │ Workers=5                │
        │ QueueSize=100            │
        └──────────────────────────┘

Configuration Options:
- MEMORY_LIMIT: Memory per container (128m, 256m, etc.)
- MEMORY_SWAP: Swap memory allowed (-1 = disabled)
- CPU_LIMIT: CPU cores per container (0.25, 0.5, 1.0, etc.)
- PIDS_LIMIT: Max processes per container (256, 512, etc.)
- DEFAULT_TIMEOUT: Execution timeout in seconds (5, 10, etc.)
- WORKER_COUNT: Concurrent workers in pool (1-10)
- QUEUE_SIZE: Job queue buffer size (50-1000)
```

## Thread Safety & Concurrency

### Execution Store (handlers.go)

```go
var (
    executionStore = make(map[string]*ExecutionResponse)
    storeMutex     sync.RWMutex
)

// Read operations use RLock (multiple readers)
storeMutex.RLock()
result := executionStore[id]
storeMutex.RUnlock()

// Write operations use Lock (exclusive access)
storeMutex.Lock()
executionStore[id] = response
storeMutex.Unlock()
```

**Why RWMutex?** Multiple workers can read results simultaneously while one worker writes the result.

### Test Cases (testcases.go)

```go
var testCasesMutex sync.RWMutex
var problemTestCases = map[string][]TestCase{}

// Validation reads are highly frequent, writes are rare
// RWMutex allows 1000+ concurrent reads
// while excluding writes during reads
```

**Performance Impact:** Negligible - locks held for microseconds

### Job Queue (queue.go)

```go
type JobQueue struct {
    jobs chan *Job        // Buffered channel (thread-safe)
    // No mutex needed - channels are inherently thread-safe
}

// Multiple goroutines can submit jobs safely
jobQueue.Submit(job)  // Safe from multiple clients
```

**Why Channels?** Built-in synchronization primitive in Go, optimized for exactly this pattern

## Memory Management

```
Total Memory Usage:
├── Base Server: ~10-20 MB
├── Execution Store: ~1-2 MB per 1000 executions
├── Test Cases: ~5-10 MB (typical: 100+ test cases)
└── Job Queue: ~100 KB (50-100 jobs in flight)

Total without containers: ~30-50 MB

Per Container:
├── Base: ~30 MB (Alpine + runtimes)
├── Memory Limit: 128 MB (configurable)
└── Typical Usage: 40-60 MB per execution

Cleanup:
- Containers: Auto-removed with --rm flag
- Execution results: Kept in memory indefinitely
  (TODO: Add cleanup for old executions)
```

## Scaling Considerations

### Current Limits

- Max concurrent executions: WORKER_COUNT (5 default)
- Max queued jobs: QUEUE_SIZE (100 default)
- Max test cases: Limited only by RAM (~10K per GB)

### Scaling Up

1. Increase WORKER_COUNT to 20-50
2. Increase QUEUE_SIZE to 500-1000
3. Run multiple server instances behind load balancer
4. Add distributed queue (Redis, RabbitMQ) for multi-instance sync
5. Migrate execution store to database for persistence

### Database Migration Path (Future)

If you need persistence:

```go
// Current
var executionStore = map[string]*ExecutionResponse{}
func getResult(id string) *ExecutionResponse {}

// Future with database
type ExecutionRepository interface {
    Store(id string, result *ExecutionResponse) error
    Get(id string) (*ExecutionResponse, error)
    List(problemID string) ([]*ExecutionResponse, error)
}

// Usage remains the same in handlers.go
```

## Security Architecture

### Isolation Layers

```
1. Network Isolation: Containers can't reach host network
2. Filesystem Isolation: Containers have limited /tmp access
3. Process Isolation: --pids-limit prevents fork bombs
4. Resource Isolation: --memory and --cpus prevent resource exhaustion
5. Time Isolation: Context timeout prevents infinite loops
```

### Attack Scenarios Mitigated

| Attack               | Mitigation                        |
| -------------------- | --------------------------------- |
| Infinite loop        | 5s timeout + context cancellation |
| Memory bomb          | 128m limit + swap disabled        |
| Fork bomb            | pids-limit=256                    |
| Disk fill            | Containers removed immediately    |
| Network access       | No network access in container    |
| Privilege escalation | Non-root container execution      |

## Monitoring & Debugging

### Queue Status Endpoint

```bash
GET /queue/status
{
    "active_jobs": 2,
    "queue_length": 5
}
```

### Execution Result Retrieval

```bash
GET /result/:executionID
{
    "execution_id": "...",
    "status": "completed|running|queued|error",
    "output": "...",
    "error": "...",
    "exit_code": 0,
    "execution_time": 250.5
}
```

### Server Logs (Gin default)

```
[GIN] 2026/01/12 - 10:40:38 | 202 |    507.1µs | 127.0.0.1 | POST /submit
[GIN] 2026/01/12 - 10:40:46 | 200 |    250.5ms | 127.0.0.1 | POST /validate
```

## Next Steps for Production

1. ✅ Security: Docker isolation (DONE)
2. ✅ Scalability: Job queue with workers (DONE)
3. ✅ Configuration: Environment variables (DONE)
4. ✅ Test validation: In-memory test cases (DONE)
5. ⏳ Persistence: Add database integration
6. ⏳ Monitoring: Add metrics/prometheus
7. ⏳ Authentication: Add JWT/API keys
8. ⏳ Rate limiting: Add request throttling
9. ⏳ Logging: Structured JSON logs
10. ⏳ Health checks: Liveness/readiness probes
