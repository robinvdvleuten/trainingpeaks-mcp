---
module: HTTP Server
date: 2026-01-21
problem_type: developer_experience
component: tooling
symptoms:
  - "No visibility into incoming HTTP requests"
  - "Cannot debug OAuth metadata discovery failures"
  - "MCP Inspector shows 'Failed to discover OAuth metadata' with no server-side logs"
root_cause: missing_tooling
resolution_type: code_fix
severity: medium
tags: [logging, middleware, http, slog, sse, debugging, observability]
---

# Add HTTP Request Logging Middleware

## Problem

No visibility into incoming HTTP requests to the server. When the MCP Inspector showed "Failed to discover OAuth metadata", there was no way to see what URL it was actually requesting.

## Environment

- Module: HTTP Server (`server/server.go`)
- Go Version: 1.24+
- Date: 2026-01-21

## Symptoms

- MCP Inspector OAuth flow fails at "Metadata Discovery"
- No server-side logs showing incoming requests
- Cannot determine if client is requesting wrong URL or server is responding incorrectly

## Solution

Added logging middleware that logs both request arrival and response completion.

### Implementation in `server/server.go`

```go
// loggingMiddleware logs HTTP requests and responses.
func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        // Log request immediately (important for SSE which may run for hours)
        logger.Info("request",
            "method", r.Method,
            "path", r.URL.Path,
        )

        // Wrap ResponseWriter to capture status code
        wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}

        next.ServeHTTP(wrapped, r)

        // Log response when complete
        logger.Info("response",
            "method", r.Method,
            "path", r.URL.Path,
            "status", wrapped.status,
            "duration", time.Since(start),
        )
    })
}

// responseWriter wraps http.ResponseWriter to capture status code.
type responseWriter struct {
    http.ResponseWriter
    status int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.status = code
    rw.ResponseWriter.WriteHeader(code)
}

// Flush implements http.Flusher (required for SSE streaming).
func (rw *responseWriter) Flush() {
    if f, ok := rw.ResponseWriter.(http.Flusher); ok {
        f.Flush()
    }
}

// Unwrap returns the underlying ResponseWriter (for middleware compatibility).
func (rw *responseWriter) Unwrap() http.ResponseWriter {
    return rw.ResponseWriter
}
```

### Wrapping the mux in `NewServer`

```go
return &Server{
    httpServer: &http.Server{
        Addr:    cfg.addr,
        Handler: loggingMiddleware(cfg.logger, mux),
    },
    logger: cfg.logger,
}
```

## Why This Works

### Two-Phase Logging

1. **Request log** - Fires immediately when request arrives
2. **Response log** - Fires when response completes with status and duration

This is critical for SSE (Server-Sent Events) connections used by MCP, which can run for hours. Without the immediate request log, you'd have no visibility until the connection closes.

### SSE Streaming Support

The `Flush()` method is **essential**. The MCP SDK uses SSE for streaming:
- Sends `text/event-stream` content type
- Calls `Flush()` after each event
- Without Flusher support, events queue up and client times out

### Middleware Compatibility

The `Unwrap()` method allows other middleware to access the underlying ResponseWriter, following Go 1.20+ conventions.

## Example Output

```
INFO request method=GET path=/.well-known/oauth-protected-resource
INFO response method=GET path=/.well-known/oauth-protected-resource status=200 duration=1.2ms
INFO request method=POST path=/mcp
INFO response method=POST path=/mcp status=401 duration=0.5ms
```

## Prevention

### When Wrapping ResponseWriter

Always implement these interfaces when wrapping `http.ResponseWriter`:

1. **`Flush()`** - Required for SSE, chunked encoding, real-time streaming
2. **`Unwrap()`** - Required for middleware compatibility (Go 1.20+)
3. **`WriteHeader()`** - Required to capture status code

### Testing

The middleware is automatically tested by existing server tests - the log output appears in test runs, confirming the wrapper doesn't break any functionality.

## Related Issues

- See also: [MCP Bearer Token Authentication](../security-issues/mcp-bearer-token-authentication-20260121.md) - Auth middleware this logging helps debug
- See also: [MCP Stdio to Streamable HTTP](../integration-issues/mcp-stdio-to-streamable-http-20260121.md) - Transport layer this logs

## Files Changed

- `server/server.go` - Added `loggingMiddleware`, `responseWriter` type with `Flush()` and `Unwrap()`
