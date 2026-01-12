# Using .env Configuration

## Files

- **`.env`** - Your actual configuration (git-ignored)
- **`.env.example`** - Example configurations for reference

## How It Works

When the server starts, it:

1. Looks for `.env` file in the current directory
2. Loads variables from `.env` if found
3. Uses environment variables if `.env` not present
4. Falls back to hardcoded defaults

**Priority Order:**

```
.env file > Environment variables > Defaults
```

## Quick Start

### Option 1: Edit `.env` (Easiest)

```bash
# Edit .env file
MEMORY_LIMIT=256m
CPU_LIMIT=0.5
WORKER_COUNT=8

# Run server (loads from .env automatically)
code-runner.exe
```

### Option 2: Use Environment Variables

```bash
# PowerShell
$env:MEMORY_LIMIT='256m'
$env:CPU_LIMIT='0.5'
code-runner.exe

# CMD
set MEMORY_LIMIT=256m
set CPU_LIMIT=0.5
code-runner.exe

# Linux/macOS
export MEMORY_LIMIT=256m
export CPU_LIMIT=0.5
./code-runner
```

### Option 3: Docker Compose

`.env` variables are automatically used by Docker Compose:

```bash
# Edit .env file as needed
docker-compose up --build
```

## Configuration Presets

### For Simple Problems (Fast)

```bash
cp .env.example .env
# Edit .env to:
MEMORY_LIMIT=64m
CPU_LIMIT=0.125
WORKER_COUNT=10
```

### For Algorithms (Balanced)

```bash
# Default .env is already optimized for this
code-runner.exe
```

### For Heavy Computation

```bash
# Edit .env to:
MEMORY_LIMIT=512m
CPU_LIMIT=1.0
WORKER_COUNT=4
DEFAULT_TIMEOUT=30
```

## Monitoring Configuration

Start the server and it will log the loaded configuration:

```bash
$ code-runner.exe
Config loaded: Memory=128m, CPU=0.25, Workers=5, Timeout=5s
Server running on :8080
```

## Environment Variables Reference

| Variable          | Values                        | Default |
| ----------------- | ----------------------------- | ------- |
| `MEMORY_LIMIT`    | `64m`, `128m`, `256m`, `512m` | `128m`  |
| `MEMORY_SWAP`     | Same as `MEMORY_LIMIT`        | `128m`  |
| `CPU_LIMIT`       | `0.125`, `0.25`, `0.5`, `1.0` | `0.25`  |
| `PIDS_LIMIT`      | `5`, `10`, `20`               | `10`    |
| `DEFAULT_TIMEOUT` | `5`, `10`, `30`, `60`         | `5`     |
| `WORKER_COUNT`    | `1`-`20`                      | `5`     |
| `QUEUE_SIZE`      | `50`, `100`, `200`            | `100`   |

## Common Setups

### Development

```env
MEMORY_LIMIT=128m
CPU_LIMIT=0.25
WORKER_COUNT=5
QUEUE_SIZE=100
```

### Testing (Resource Constrained)

```env
MEMORY_LIMIT=64m
CPU_LIMIT=0.125
WORKER_COUNT=2
QUEUE_SIZE=50
```

### Production (High Load)

```env
MEMORY_LIMIT=256m
CPU_LIMIT=0.5
WORKER_COUNT=10
QUEUE_SIZE=200
DEFAULT_TIMEOUT=10
```

### Multiple Instances

```env
MEMORY_LIMIT=128m
CPU_LIMIT=0.25
WORKER_COUNT=3
QUEUE_SIZE=50
```

## Troubleshooting

**"No .env file found"** - This is OK

- Server still works with defaults
- Create `.env` if you want custom settings

**Settings not applying**

- Check `.env` syntax (no spaces around `=`)
- Verify file is in same directory as executable
- Check server logs for loaded config

**Override .env with env var**

```bash
$env:MEMORY_LIMIT='512m'  # This overrides .env
code-runner.exe
```

## Git Best Practices

- ✅ Commit `.env.example` with example values
- ❌ Never commit `.env` with secrets or sensitive config
- ✓ Add `.env` to `.gitignore` (already done)
- ✓ Document all variables in `.env.example`

## Docker Compose with Custom .env

Create multiple configs:

```bash
# .env (development)
MEMORY_LIMIT=128m
WORKER_COUNT=5

# .env.prod (production)
MEMORY_LIMIT=256m
WORKER_COUNT=10

# Run with production config
docker-compose --env-file .env.prod up
```
