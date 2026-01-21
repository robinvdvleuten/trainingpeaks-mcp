---
module: MCP Transport
date: 2026-01-21
problem_type: integration_issue
component: tooling
symptoms:
  - "Stdio transport requires logging to stderr (stdout reserved for JSON-RPC)"
  - "Server lifecycle tied to client process"
  - "SSE transport deprecated in favor of Streamable HTTP"
root_cause: config_error
resolution_type: workflow_improvement
severity: medium
tags: [mcp, transport, streamable-http, stdio, http-server, graceful-shutdown]
---

# MCP Transport: Stdio to Streamable HTTP Migration

## Problem Description

The MCP server was using stdio transport (JSON-RPC over stdin/stdout), which had several limitations:

1. **Logging constraint**: All logs MUST go to stderr because stdout is reserved for JSON-RPC messages
2. **Lifecycle coupling**: Server process is spawned and managed by the client
3. **Deprecation**: SSE transport (2024-11-05 spec) is deprecated; Streamable HTTP (2025-03-26 spec) is the current standard

## Investigation

### What We Tried

1. **Considered SSE transport** - But it's being deprecated in favor of Streamable HTTP
2. **Researched `handler.Close()`** - The design docs mentioned it, but `closeAll()` is unexported in SDK v1.2.0

### Key Findings

From the MCP Go SDK source (`mcp/streamable.go`):

```go
type StreamableHTTPOptions struct {
    Stateless      bool           // Skip session ID validation
    JSONResponse   bool           // Return application/json instead of text/event-stream
    Logger         *slog.Logger   // Optional logger
    EventStore     EventStore     // Enable stream resumption
    SessionTimeout time.Duration  // Close idle sessions after duration
}
```

## Root Cause

Not a bug - this was a planned migration to adopt the current MCP transport standard.

## Solution

### 1. Replace stdio transport with Streamable HTTP

**Before (stdio):**

```go
// Logger to stderr - stdout reserved for JSON-RPC
logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

server := mcp.NewServer(client, mcp.WithLogger(logger))
if err := server.Run(ctx, &gomcp.StdioTransport{}); err != nil {
    // ...
}
```

**After (Streamable HTTP):**

```go
// Logger can now use stdout (no JSON-RPC conflict)
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

mcpServer := mcp.NewServer(client, mcp.WithLogger(logger))

handler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
    return mcpServer
}, &gomcp.StreamableHTTPOptions{
    SessionTimeout: 5 * time.Minute,
    Logger:         logger,
})

mux := http.NewServeMux()
mux.Handle("/mcp", handler)

addr := net.JoinHostPort(host, port)  // Handles IPv6 correctly

srv := &http.Server{
    Addr:    addr,
    Handler: mux,
}
```

### 2. Implement graceful shutdown

```go
// Wait for shutdown signal
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
<-ctx.Done()

logger.Info("shutdown signal received")

// IMPORTANT: Use a FRESH context, not the cancelled signal context
shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

if err := srv.Shutdown(shutdownCtx); err != nil {
    logger.Error("shutdown error", "error", err)
}
```

### 3. Update client configuration

**Before (command-based):**

```json
{
  "mcpServers": {
    "trainingpeaks": {
      "command": "go",
      "args": ["run", "."],
      "cwd": "/path/to/tp-mcp",
      "env": { ... }
    }
  }
}
```

**After (URL-based):**

```json
{
  "mcpServers": {
    "trainingpeaks": {
      "url": "http://localhost:8080/mcp"
    }
  }
}
```

## Key Differences

| Aspect | Stdio | Streamable HTTP |
|--------|-------|-----------------|
| Logger output | `os.Stderr` (required) | `os.Stdout` (safe) |
| Transport | `StdioTransport{}` | `NewStreamableHTTPHandler()` |
| Lifecycle | Process spawned by client | Server runs independently |
| Shutdown | Context cancellation | `srv.Shutdown(ctx)` |
| Client config | Command + args | URL only |

## Prevention

### Best Practices for MCP Transport Selection

1. **Use Streamable HTTP** for production servers - it's the current standard
2. **Use same logger instance** across all components (API client, MCP server, HTTP handler)
3. **Use `net.JoinHostPort()`** for address construction (handles IPv6)
4. **Use fresh context for shutdown** - the signal context is already cancelled

### Gotchas

1. **`handler.Close()` is unexported** - Don't rely on it; `srv.Shutdown()` is sufficient
2. **Server must start first** - Unlike stdio, clients can't spawn the server
3. **Session timeout** - Configure `SessionTimeout` to prevent session leaks

## Related Issues

- [MCP Go SDK - Streamable Transport](https://github.com/modelcontextprotocol/go-sdk/blob/main/docs/protocol.md)
- [MCP Specification - Transports](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports)

## Files Changed

- `main.go` - Replaced stdio with Streamable HTTP handler
- `mcp/server.go` - Removed stderr comment from `WithLogger`
- `AGENTS.md` - Updated transport documentation
