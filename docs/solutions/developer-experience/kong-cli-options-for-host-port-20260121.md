---
module: CLI
date: 2026-01-21
problem_type: developer_experience
component: tooling
symptoms:
  - "Host/port configuration only available via environment variables"
  - "No --help output to show available options"
  - "Container deployments require different configuration approach than local development"
root_cause: incomplete_setup
resolution_type: workflow_improvement
severity: low
tags: [cli, kong, configuration, environment-variables, flags]
---

# Add Kong CLI Options for Host/Port Configuration

## Problem Description

The MCP server only supported HOST and PORT configuration via environment variables:

```go
// Get host/port from env with defaults
host := os.Getenv("HOST")
if host == "" {
    host = "localhost"
}
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}
```

This had several limitations:

1. **No discoverability** - Users had to read documentation to know what env vars were available
2. **No `--help` output** - Standard CLI conventions not followed
3. **Inflexible** - CLI tools typically support both flags and env vars

## Investigation

### Requirements

1. Replace env var configuration with CLI flags
2. Maintain backward compatibility (env vars should still work for containers)
3. CLI flags should take precedence over env vars
4. Add professional `--help` output

### Library Selection

Chose [alecthomas/kong](https://github.com/alecthomas/kong) because:

- Struct-based declarative API (matches Go idioms)
- Built-in env var fallback via `env:` tag
- Auto-generated help output
- Type-safe parsing (int for port, not string)
- Minimal dependencies

## Root Cause

Not a bug - this was a planned enhancement to improve developer experience by adding standard CLI conventions.

## Solution

### 1. Add Kong dependency

```bash
go get github.com/alecthomas/kong
```

### 2. Define CLI struct with env var fallback

```go
var cli struct {
    Host string `default:"localhost" env:"HOST" help:"Host to bind the server to." short:"H"`
    Port int    `default:"8080" env:"PORT" help:"Port to bind the server to." short:"p"`
}
```

Key design decisions:

- **`env:"HOST"`** - Maintains backward compatibility with env var configuration
- **`int` for port** - Type-safe; Kong handles string-to-int conversion
- **`short:"H"`** - Uses uppercase H to avoid conflict with `-h` (help)

### 3. Parse CLI args early in main()

```go
func main() {
    kong.Parse(&cli,
        kong.Name("trainingpeaks-mcp"),
        kong.Description("MCP server for TrainingPeaks fitness data"),
    )
    // ... rest of main
}
```

### 4. Use CLI values

```go
addr := net.JoinHostPort(cli.Host, strconv.Itoa(cli.Port))
```

## Result

### Help output

```
Usage: trainingpeaks-mcp [flags]

MCP server for TrainingPeaks fitness data

Flags:
  -h, --help             Show context-sensitive help.
  -H, --host="localhost" Host to bind the server to ($HOST).
  -p, --port=8080        Port to bind the server to ($PORT).
```

### Usage examples

```bash
# Using defaults (localhost:8080)
./trainingpeaks-mcp

# With CLI options
./trainingpeaks-mcp --host 0.0.0.0 --port 9000

# Short form
./trainingpeaks-mcp -H 0.0.0.0 -p 9000

# Still works with env vars (useful for containers)
HOST=0.0.0.0 PORT=9000 ./trainingpeaks-mcp

# CLI flags override env vars
HOST=127.0.0.1 ./trainingpeaks-mcp --host 0.0.0.0  # Uses 0.0.0.0
```

## Prevention / Best Practices

### When to use this pattern

- Any Go CLI tool that needs configuration options
- When you want both CLI flags and env var support
- When you need professional `--help` output

### Security consideration

Credentials should **never** be exposed via CLI flags (visible in `ps` output). Keep `TP_USERNAME` and `TP_PASSWORD` as env-only:

```go
// Credentials remain env-only (not in cli struct)
username := os.Getenv("TP_USERNAME")
password := os.Getenv("TP_PASSWORD")
```

### Kong best practices

1. Use `env:` tag for container-friendly configuration
2. Use `int` types for numeric values (type-safe)
3. Add `kong.Name()` and `kong.Description()` for professional help output
4. Avoid `-h` short flag (reserved for help)

## Files Changed

- `main.go` - Added CLI struct, kong.Parse(), replaced env var logic
- `go.mod` - Added `github.com/alecthomas/kong v1.13.0`
- `AGENTS.md` - Updated "Running the Server" documentation

## Related Documentation

- [MCP Transport Migration](../integration-issues/mcp-stdio-to-streamable-http-20260121.md) - Related server configuration changes
