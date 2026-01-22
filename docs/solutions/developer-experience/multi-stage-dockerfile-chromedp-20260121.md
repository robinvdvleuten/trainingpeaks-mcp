---
module: Deployment
date: 2026-01-21
problem_type: developer_experience
component: containerization
symptoms:
  - "Need to containerize Go application with chromedp browser automation"
  - "Chromium dependencies are complex to install manually"
  - "glibc/musl compatibility issues when mixing Alpine with Chromium"
root_cause: missing_feature
resolution_type: new_feature
severity: low
tags: [docker, dockerfile, multi-stage, chromedp, chromium, headless-shell, containerization, golang]
---

# Multi-stage Dockerfile with chromedp/headless-shell

## Problem Description

The TrainingPeaks MCP server uses chromedp for browser-based authentication. Containerizing this application requires:

1. A Go build environment
2. Headless Chromium runtime for browser automation
3. Proper signal handling for graceful shutdown
4. Security (non-root user)

Initial attempts to use Alpine with Chromium packages led to complexity and potential glibc/musl compatibility issues.

## Investigation

### What We Analyzed

1. **chromedp/headless-shell image**: Official Docker image maintained by chromedp team
2. **Alpine vs Debian**: chromedp/headless-shell is Debian-based (glibc), Alpine uses musl
3. **Copying binaries between images**: Not recommended due to library incompatibility

### Options Considered

| Option | Pros | Cons |
|--------|------|------|
| Alpine + chromium pkg | Smaller base | Complex deps, potential musl issues |
| Alpine + chromium-headless-shell pkg | Native Alpine | Larger (~200MB), more deps to manage |
| chromedp/headless-shell base | Purpose-built, maintained | Debian-based (not Alpine) |
| Copy from chromedp/headless-shell to Alpine | Smaller final image | glibc/musl incompatibility |

**Decision**: Use `chromedp/headless-shell:stable` as runtime base with `golang:1.24-bookworm` builder for Debian consistency throughout.

## Solution

### Multi-stage Dockerfile

```dockerfile
# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Build the Go binary
# ==============================================================================
FROM golang:1.24-bookworm AS builder

WORKDIR /src

# Copy dependency files first for layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build static binary with optimizations
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /trainingpeaks-mcp .

# ==============================================================================
# Stage 2: Runtime with headless Chrome
# ==============================================================================
FROM chromedp/headless-shell:stable

# Install tini for proper signal handling and zombie reaping
RUN apt-get update && apt-get install -y --no-install-recommends \
    tini \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user for security
RUN groupadd -r app && useradd -r -g app app

WORKDIR /app

# Copy binary from builder with correct ownership
COPY --chown=app:app --from=builder /trainingpeaks-mcp .

# Switch to non-root user
USER app

# Expose default port
EXPOSE 8080

# Use tini as init to handle signals and reap zombies
ENTRYPOINT ["/usr/bin/tini", "--"]

# Run the application
CMD ["./trainingpeaks-mcp"]
```

### Key Design Decisions

1. **Debian throughout**: Both stages use Debian-based images (bookworm, chromedp/headless-shell) for glibc consistency

2. **Layer caching**: `go.mod` and `go.sum` copied before source code so dependency download is cached

3. **Static binary**: `CGO_ENABLED=0` produces a static binary with no runtime dependencies

4. **Size optimization**: `-ldflags="-s -w"` strips symbol table and debug info (~30-40% smaller)

5. **tini init**: Handles SIGTERM properly and reaps zombie processes from Chromium

6. **Non-root user**: Application runs as `app` user for security

7. **COPY --chown**: Sets ownership during copy, eliminating separate `chown` layer

### Running the Container

```bash
# Build
docker build -t trainingpeaks-mcp .

# Run (--shm-size is critical for Chromium)
docker run -d \
  -p 8080:8080 \
  -e TP_USERNAME="user" \
  -e TP_PASSWORD="pass" \
  -e AUTH_TOKEN="secret" \
  --shm-size=2g \
  trainingpeaks-mcp
```

### Critical: Shared Memory

Chromium requires adequate shared memory. Without `--shm-size`, you'll see `BUS_ADRERR` crashes:

```bash
# Option 1: Increase shm size
--shm-size=2g

# Option 2: Mount host shm
-v /dev/shm:/dev/shm
```

## Why This Works

1. **chromedp/headless-shell**: Pre-configured with all Chromium dependencies, maintained by chromedp team
2. **Consistent libc**: Both stages use glibc, avoiding musl compatibility issues
3. **Minimal runtime**: Only tini added to base image
4. **Proper init**: tini ensures clean shutdown and zombie reaping

## Expected Image Size

~200-250MB total:
- chromedp/headless-shell base: ~150-200MB
- Go binary: ~15-20MB
- tini: ~1MB

## Prevention / Best Practices

### When to Use This Pattern

Use chromedp/headless-shell when:
- Application uses chromedp for browser automation
- You need headless Chromium in a container
- You want maintained Chromium updates

### Container Security

- Always use non-root user
- Use tini or `--init` flag for proper signal handling
- Pass secrets via environment variables, not build args

### chromedp Container Flags

The application's `session/session.go` already sets required flags:

```go
chromedp.Flag("headless", true),
chromedp.Flag("disable-gpu", true),
chromedp.Flag("no-sandbox", true),  // Required in containers
```

## Files Changed

- `Dockerfile` (new) - Multi-stage build configuration

## Related Issues

- [token-cache-persistence-20260121.md](./token-cache-persistence-20260121.md) - OAuth2 token caching for faster container startup
- [chromedp-remote-allocator-docker-20260122.md](../integration-issues/chromedp-remote-allocator-docker-20260122.md) - **Critical**: chromedp must use `NewRemoteAllocator` to connect to headless-shell's running Chrome instance
- [chromedp/docker-headless-shell](https://github.com/chromedp/docker-headless-shell) - Official Docker image repository

## Verification

```bash
# Build the image
docker build -t trainingpeaks-mcp .

# Test startup
docker run --rm trainingpeaks-mcp --help

# Run with credentials
docker run --rm \
  -p 8080:8080 \
  -e TP_USERNAME="test" \
  -e TP_PASSWORD="test" \
  -e AUTH_TOKEN="test-token" \
  --shm-size=2g \
  trainingpeaks-mcp

# Verify MCP endpoint
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer test-token" \
  -d '{"jsonrpc":"2.0","method":"tools/list","id":1}'
```
