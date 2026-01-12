# Configuration Guide

## Environment Variables

All resource limits and queue settings can be configured via environment variables.

### Resource Limits (Docker Container)

| Variable       | Default | Description                      | HackerRank Typical     |
| -------------- | ------- | -------------------------------- | ---------------------- |
| `MEMORY_LIMIT` | `128m`  | RAM limit per container          | `128m`, `256m`         |
| `MEMORY_SWAP`  | `128m`  | Swap memory limit                | Same as `MEMORY_LIMIT` |
| `CPU_LIMIT`    | `0.25`  | CPU cores (0.25 = 25% of 1 core) | `0.25`, `0.5`          |
| `PIDS_LIMIT`   | `10`    | Max processes per container      | `10`, `20`             |

### Execution Settings

| Variable          | Default | Description                                 |
| ----------------- | ------- | ------------------------------------------- |
| `DEFAULT_TIMEOUT` | `5`     | Default code execution timeout in seconds   |
| `WORKER_COUNT`    | `5`     | Number of concurrent code execution workers |
| `QUEUE_SIZE`      | `100`   | Max jobs buffered in queue                  |

## Configuration Examples

### Conservative (Embedded/IoT)

```bash
export MEMORY_LIMIT=64m
export CPU_LIMIT=0.125      # 12.5% of 1 core
export WORKER_COUNT=2
export QUEUE_SIZE=50
```

### Standard HackerRank

```bash
export MEMORY_LIMIT=128m
export CPU_LIMIT=0.25
export WORKER_COUNT=5
export QUEUE_SIZE=100
```

### High-Performance

```bash
export MEMORY_LIMIT=256m
export CPU_LIMIT=0.5
export WORKER_COUNT=10
export QUEUE_SIZE=200
```

## Running with Custom Config

### Direct Executable

```bash
# Windows
set MEMORY_LIMIT=128m
set CPU_LIMIT=0.25
code-runner.exe

# Linux/macOS
export MEMORY_LIMIT=128m
export CPU_LIMIT=0.25
./code-runner
```

### Docker Compose

Environment variables are already set in `docker-compose.yml`:

```bash
docker-compose up --build
```

To override, create `.env` file:

```bash
# .env
MEMORY_LIMIT=256m
CPU_LIMIT=0.5
WORKER_COUNT=8
```

Then run:

```bash
docker-compose --env-file .env up
```

### Go Run (Development)

```bash
$env:MEMORY_LIMIT='128m'; $env:CPU_LIMIT='0.25'; go run .
```

## Default Benchmarks

With **default settings** (Memory=128m, CPU=0.25, Workers=5):

| Code Type             | Typical Time | Memory  | Result              |
| --------------------- | ------------ | ------- | ------------------- |
| Simple print          | 100-200ms    | 5-10m   | ✓                   |
| Loop/arithmetic       | 200-500ms    | 10-30m  | ✓                   |
| String operations     | 500ms-1s     | 20-50m  | ✓                   |
| Sorting (1000 items)  | 500ms-1s     | 30-60m  | ✓                   |
| Sorting (10000 items) | 1-2s         | 60-100m | ✓                   |
| Recursive algorithms  | 500ms-2s     | 30-80m  | ✓                   |
| Heavy computation     | 2-5s         | 80-120m | ✗ (exceeds timeout) |

## Memory Recommendations

**Per Language:**

- **Python**: 64-128m (slower startup)
- **JavaScript**: 80-160m (moderate)
- **Go**: 32-96m (fast startup)
- **C++**: 16-64m (compiled)
- **Java**: 128-256m (heavy startup)

**Per Use Case:**

- **Simple coding problems**: 64-128m
- **Algorithm problems**: 128-256m
- **Complex computations**: 256-512m
- **Data structures**: 128-256m

## Monitoring Resource Usage

Check how much memory containers actually use:

```bash
docker stats --format "table {{.Container}}\t{{.MemUsage}}\t{{.CPUPerc}}"
```

## Best Practices

1. **Start Conservative**: Begin with `128m` and increase if needed
2. **Match Problem Type**: Adjust for expected code complexity
3. **Monitor in Production**: Track actual usage with `docker stats`
4. **Leave Headroom**: Don't use 100% of available memory
5. **Test Limits**: Run worst-case code to find optimal settings
6. **Document Changes**: Keep notes of what limits work best

## Troubleshooting

### "Out of Memory" Error

```bash
# Increase memory limit
export MEMORY_LIMIT=256m
```

### Slow Execution

```bash
# Increase CPU limit
export CPU_LIMIT=0.5

# Or increase workers for concurrent jobs
export WORKER_COUNT=8
```

### Too Many Queued Jobs

```bash
# Increase workers to process faster
export WORKER_COUNT=10

# Or increase queue size
export QUEUE_SIZE=200
```

### Timeout Issues

```bash
# For known slow problems, increase timeout per request:
# Client sends {"timeLimit": 10} instead of using DEFAULT_TIMEOUT
```

## Production Considerations

For a HackerRank-like platform with **1000+ daily submissions**:

```bash
MEMORY_LIMIT=256m
MEMORY_SWAP=256m
CPU_LIMIT=0.5
PIDS_LIMIT=20
WORKER_COUNT=10
QUEUE_SIZE=200
DEFAULT_TIMEOUT=10
```

**Resources per 10 concurrent jobs:**

- Memory: ~2.5GB (256m × 10)
- CPU: ~5 cores (0.5 × 10)
- Disk: ~1GB for temp files

Scale horizontally (multiple instances) for larger loads.
