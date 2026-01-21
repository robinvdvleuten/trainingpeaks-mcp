---
module: HTTP Server
date: 2026-01-21
problem_type: security_issue
component: authentication
symptoms:
  - "MCP endpoint exposed without authentication"
  - "Any client can connect to /mcp without credentials"
  - "No protection against unauthorized API access"
root_cause: missing_permission
resolution_type: code_fix
severity: high
tags: [authentication, bearer-token, mcp, security, middleware, constant-time-comparison]
---

# Add Bearer Token Authentication to MCP Endpoint

## Problem

The MCP server's `/mcp` endpoint was publicly accessible without any authentication, allowing any client to connect and use the TrainingPeaks API tools.

## Environment

- Module: HTTP Server (`server/server.go`)
- Go Version: 1.24+
- MCP SDK: `github.com/modelcontextprotocol/go-sdk` v1.2.0
- Date: 2026-01-21

## Symptoms

- MCP endpoint `/mcp` accepts connections without credentials
- No Authorization header validation
- Production deployments vulnerable to unauthorized access

## What Didn't Work

**Direct solution:** The problem was identified and a solution designed using the MCP Go SDK's built-in `auth.RequireBearerToken` middleware.

## Solution

Implemented bearer token authentication using the SDK's middleware with a static token from environment variable.

### 1. Added auth middleware to `server/server.go`

**New imports:**

```go
import (
    "crypto/subtle"
    "fmt"
    
    "github.com/modelcontextprotocol/go-sdk/auth"
)
```

**Token verifier using constant-time comparison:**

```go
// staticTokenVerifier creates a TokenVerifier for a static bearer token.
// Uses constant-time comparison to prevent timing attacks.
func staticTokenVerifier(expectedToken string) auth.TokenVerifier {
    expected := []byte(expectedToken)

    return func(ctx context.Context, token string, req *http.Request) (*auth.TokenInfo, error) {
        // ConstantTimeCompare handles length differences (returns 0 if lengths differ)
        if subtle.ConstantTimeCompare([]byte(token), expected) != 1 {
            return nil, fmt.Errorf("%w: invalid token", auth.ErrInvalidToken)
        }

        return &auth.TokenInfo{
            // Static tokens never expire - set far future expiration
            Expiration: time.Now().Add(365 * 24 * time.Hour),
        }, nil
    }
}
```

**Added `WithAuthToken` option:**

```go
// WithAuthToken enables bearer token authentication.
func WithAuthToken(token string) Option {
    return func(c *config) { c.authToken = token }
}
```

**Wrapped MCP handler with auth middleware:**

```go
// Create MCP handler
mcpHandler := gomcp.NewStreamableHTTPHandler(...)

// Wrap MCP handler with auth middleware
authMiddleware := auth.RequireBearerToken(
    staticTokenVerifier(cfg.authToken),
    nil, // No scopes required for static token
)

// Register endpoints - auth only on /mcp, other endpoints can be public
mux := http.NewServeMux()
mux.Handle("/mcp", authMiddleware(mcpHandler))
```

### 2. Required environment variable in `main.go`

```go
authToken := os.Getenv("AUTH_TOKEN")
if authToken == "" {
    logger.Error("missing required environment variable", "required", "AUTH_TOKEN")
    os.Exit(1)
}

srv := server.NewServer(mcpServer,
    server.WithAddr(addr),
    server.WithLogger(logger),
    server.WithAuthToken(authToken),
)
```

### 3. Client configuration (Cursor)

```json
{
  "mcpServers": {
    "trainingpeaks": {
      "url": "http://localhost:8080/mcp",
      "headers": {
        "Authorization": "Bearer your-secret-token"
      }
    }
  }
}
```

## Why This Works

1. **Constant-time comparison**: Using `crypto/subtle.ConstantTimeCompare` prevents timing attacks where attackers could guess the token character by character by measuring response times.

2. **SDK middleware**: The `auth.RequireBearerToken` middleware handles all HTTP-level concerns (header parsing, error responses, WWW-Authenticate headers) per RFC 9728.

3. **Scoped authentication**: Auth middleware only wraps `/mcp`, allowing future public endpoints like `/health` to remain unauthenticated.

4. **Fail-fast startup**: Server refuses to start without `AUTH_TOKEN`, preventing accidental unprotected deployments.

5. **Generic error responses**: The SDK returns generic "Unauthorized" responses without revealing whether the token was missing, malformed, or incorrect.

## Prevention

### Security Best Practices

- **Never expose credentials in CLI flags** - Token is env-only because CLI args are visible in `ps` output
- **Use HTTPS in production** - Bearer tokens should never traverse unencrypted connections
- **Use strong tokens** - Generate tokens with sufficient entropy (32+ characters)
- **Rotate tokens periodically** - Update `AUTH_TOKEN` and client configs together

### Code Patterns

- Always use `crypto/subtle.ConstantTimeCompare` for secret comparison
- Wrap only endpoints that need auth (not health checks)
- Fail fast on missing credentials at startup

## Related Issues

- See also: [oauth2 integration](../integration-issues/replace-custom-token-with-oauth2-20260121.md) - Related token handling patterns
- See also: [HTTP server extraction](../developer-experience/http-server-subpackage-extraction-20260121.md) - Server package structure this builds on

## Files Changed

- `server/server.go` - Added `staticTokenVerifier`, `WithAuthToken`, auth middleware wrapping
- `main.go` - Added `AUTH_TOKEN` env var requirement
- `server/server_test.go` - Added auth tests, updated existing tests with auth token
- `AGENTS.md` - Updated documentation with auth configuration

## OAuth Protected Resource Metadata (RFC 9728)

The server also exposes `/.well-known/oauth-protected-resource` to advertise authentication requirements to clients:

```go
// getBaseURL extracts the base URL from an incoming request.
func getBaseURL(r *http.Request) string {
    scheme := "http"
    if r.TLS != nil {
        scheme = "https"
    }
    if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
        scheme = proto
    }
    return fmt.Sprintf("%s://%s", scheme, r.Host)
}

// protectedResourceMetadataHandler returns a handler that serves OAuth 2.0
// Protected Resource Metadata with the resource URL derived from the request.
func protectedResourceMetadataHandler(resourcePath string) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        metadata := &oauthex.ProtectedResourceMetadata{
            Resource:               getBaseURL(r) + resourcePath,
            BearerMethodsSupported: []string{"header"},
            ResourceName:           "TrainingPeaks MCP Server",
        }
        auth.ProtectedResourceMetadataHandler(metadata).ServeHTTP(w, r)
    })
}
```

**Key design decisions:**

1. **Dynamic URL generation**: Resource URL computed from request `Host` header, not static config
2. **HTTPS detection**: Checks both `r.TLS` and `X-Forwarded-Proto` for reverse proxy support
3. **SDK delegation**: Wraps `auth.ProtectedResourceMetadataHandler` for CORS headers and RFC compliance
4. **Zero configuration**: No additional options needed - works correctly in any deployment

**Response example:**

```json
{
  "resource": "https://api.example.com/mcp",
  "bearer_methods_supported": ["header"],
  "resource_name": "TrainingPeaks MCP Server"
}
```
