---
module: HTTP Server
date: 2026-01-21
problem_type: architecture_improvement
component: server
symptoms:
  - "HTTP server setup embedded in main.go (27 lines)"
  - "Adding new endpoints requires modifying main.go"
  - "No separation between HTTP layer and application wiring"
root_cause: design_limitation
resolution_type: refactoring
severity: low
tags: [http-server, refactoring, functional-options, package-structure, mcp]
---

# HTTP Server Sub-Package Extraction

## Problem Description

The HTTP server creation was embedded directly in `main.go`, mixing concerns:

1. **Tight coupling**: HTTP handler setup, mux configuration, and server lifecycle all in main
2. **Limited extensibility**: Adding new HTTP endpoints required modifying `main.go`
3. **Inconsistent patterns**: Other components (`api/`, `mcp/`) used functional options, but HTTP didn't

**Before (main.go lines 70-95):**

```go
// Create Streamable HTTP handler - use same logger for consistency
handler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
    return mcpServer
}, &gomcp.StreamableHTTPOptions{
    SessionTimeout: 5 * time.Minute,
    Logger:         logger,
})

mux := http.NewServeMux()
mux.Handle("/mcp", handler)

addr := net.JoinHostPort(cli.Host, strconv.Itoa(cli.Port))

// Create HTTP server for graceful shutdown
srv := &http.Server{
    Addr:    addr,
    Handler: mux,
}

// Start server in goroutine
go func() {
    if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
        logger.Error("server error", "error", err)
        os.Exit(1)
    }
}()
```

## Solution

### 1. Create `server/` package with functional options

**New package structure:**

```
server/
├── server.go      # Server struct, options, New() constructor
└── server_test.go # Tests
```

**server/server.go:**

```go
package server

// Server wraps an HTTP server serving MCP endpoints.
type Server struct {
    httpServer *http.Server
    logger     *slog.Logger
}

// config holds server configuration (private).
type config struct {
    addr           string
    logger         *slog.Logger
    sessionTimeout time.Duration
}

// Option configures the Server.
type Option func(*config)

// WithAddr sets the address for the HTTP server to listen on.
func WithAddr(addr string) Option {
    return func(c *config) { c.addr = addr }
}

// WithLogger sets the logger for the server.
func WithLogger(logger *slog.Logger) Option {
    return func(c *config) { c.logger = logger }
}

// WithSessionTimeout sets the session timeout for MCP connections.
func WithSessionTimeout(timeout time.Duration) Option {
    return func(c *config) { c.sessionTimeout = timeout }
}

// NewServer creates a new HTTP server with MCP endpoints registered.
func NewServer(mcpServer *gomcp.Server, opts ...Option) *Server {
    cfg := &config{
        addr:           ":8080",
        logger:         slog.Default(),
        sessionTimeout: 5 * time.Minute,
    }

    for _, opt := range opts {
        opt(cfg)
    }

    // Create MCP handler
    handler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
        return mcpServer
    }, &gomcp.StreamableHTTPOptions{
        SessionTimeout: cfg.sessionTimeout,
        Logger:         cfg.logger,
    })

    // Register endpoints (all endpoints defined here)
    mux := http.NewServeMux()
    mux.Handle("/mcp", handler)

    return &Server{
        httpServer: &http.Server{
            Addr:    cfg.addr,
            Handler: mux,
        },
        logger: cfg.logger,
    }
}

func (s *Server) ListenAndServe() error
func (s *Server) Shutdown(ctx context.Context) error
func (s *Server) Close() error
```

### 2. Simplified main.go usage

**After (5 lines instead of 27):**

```go
// Create HTTP server with MCP endpoints
addr := net.JoinHostPort(cli.Host, strconv.Itoa(cli.Port))
srv := server.NewServer(mcpServer,
    server.WithAddr(addr),
    server.WithLogger(logger),
)

// Start server in goroutine
go func() {
    if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
        logger.Error("server error", "error", err)
        os.Exit(1)
    }
}()
```

### 3. Added comprehensive tests

```go
func TestNew_Defaults(t *testing.T)           // Default addr :8080, logger
func TestNew_WithOptions(t *testing.T)        // WithAddr, WithLogger, WithSessionTimeout
func TestServer_MCPEndpoint(t *testing.T)     // /mcp responds to MCP requests
func TestServer_UnknownEndpoint(t *testing.T) // 404 for unknown paths
func TestServer_Shutdown(t *testing.T)        // Graceful shutdown
func TestServer_Close(t *testing.T)           // Force close
```

## Key Design Decisions

### 1. MCP server as required argument

The `*gomcp.Server` is passed to `New()` as a required argument, not an option. This makes the dependency explicit and ensures the server can't be created without MCP.

### 2. Internal endpoint registration

Endpoints are registered inside `NewServer()`, not exposed via `Handle()` or `Mux()` methods. This:
- Keeps the mux private
- Ensures all endpoints are defined in one place
- Makes the package self-contained

### 3. Sensible defaults

Zero-options instantiation works:
- Default addr: `:8080`
- Default logger: `slog.Default()`
- Default session timeout: `5 * time.Minute`

### 4. Consistent with existing patterns

Matches the functional options style from `api/option.go`:
- Private `config` struct
- `Option` type as `func(*config)`
- `WithX()` option functions

## Prevention

### Adding New Endpoints

Future endpoints should be added in `server/server.go`:

```go
// In NewServer()
mux := http.NewServeMux()
mux.Handle("/mcp", handler)
mux.HandleFunc("/health", healthHandler)  // Add here
mux.HandleFunc("/metrics", metricsHandler)
```

### Best Practices

1. **Keep main.go minimal** - Only wiring, no HTTP setup details
2. **Use functional options** - Consistent with rest of codebase
3. **Provide defaults** - Zero-config should produce a working server
4. **Test the handler** - Use `httptest` to test without network

## Files Changed

- `server/server.go` - New HTTP server package
- `server/server_test.go` - Tests for server package
- `main.go` - Simplified to use new server package

## Related Documentation

- [MCP Stdio to Streamable HTTP Migration](../integration-issues/mcp-stdio-to-streamable-http-20260121.md) - Original HTTP setup this builds on
