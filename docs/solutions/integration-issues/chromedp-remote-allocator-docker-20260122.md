---
module: Authentication
date: 2026-01-22
problem_type: integration_issue
component: authentication
symptoms:
  - "authentication failed: failed to enable network events: context deadline exceeded"
  - "chromedp browser automation timing out in Docker container"
  - "App works locally but fails in production Docker deployment"
root_cause: config_error
resolution_type: code_fix
severity: critical
tags: [chromedp, docker, headless-shell, remote-allocator, devtools-protocol, authentication, production]
---

> **Note:** This approach has been superseded by [on-demand-chrome-authentication-20260122.md](../performance-issues/on-demand-chrome-authentication-20260122.md) which uses exec allocator for better resource efficiency. The remote allocator approach documented here is kept for historical reference.

# Troubleshooting: chromedp fails in Docker with "context deadline exceeded"

## Problem

The TrainingPeaks MCP server authentication fails immediately on startup in Docker/production with "failed to enable network events: context deadline exceeded". The same code works perfectly in local development.

## Environment

- Module: Authentication (session/session.go)
- Go Version: 1.24
- Docker Image: chromedp/headless-shell:stable
- Affected Component: Browser-based TrainingPeaks authentication
- Date: 2026-01-22

## Symptoms

- Log shows: `level=ERROR msg="authentication failed" error="failed to enable network events: context deadline exceeded"`
- Error occurs immediately after "authenticating with TrainingPeaks via browser" log message
- Container starts successfully, Chrome is running, but Go app cannot connect
- Works perfectly when running locally without Docker

## What Didn't Work

**Direct solution:** The problem was identified on first analysis of the architecture mismatch.

## Root Cause Analysis

The `chromedp/headless-shell` Docker image and the Go code had **incompatible expectations**:

| Component | Expectation | Reality |
|-----------|-------------|---------|
| **chromedp/headless-shell image** | Chrome runs as background service on port 9222 | ✅ Chrome is running |
| **Go code (NewExecAllocator)** | Launch new Chrome process from executable | ❌ No Chrome executable to launch |

The Go code used `chromedp.NewExecAllocator()` which tries to **find and launch** a Chrome executable. But in the headless-shell container, Chrome is already running as a service - there's no executable to launch.

```
Container startup:
1. chromedp/headless-shell entrypoint starts Chrome → listening on ws://localhost:9222
2. Go app starts
3. Go app calls NewExecAllocator() → tries to find/launch Chrome executable
4. Chrome executable not in expected location → timeout → "context deadline exceeded"
```

## Solution

Add support for connecting to an **existing Chrome instance** via Chrome DevTools Protocol using `chromedp.NewRemoteAllocator()`.

### 1. Add new option in `session/session.go`

```go
// WithRemoteURL sets the Chrome DevTools Protocol URL for connecting to an existing Chrome instance.
// Use this when running in Docker with chromedp/headless-shell (e.g., "ws://localhost:9222").
func WithRemoteURL(url string) Option {
    return func(s *sessionAuthenticator) {
        s.remoteURL = url
    }
}
```

### 2. Add field to sessionAuthenticator struct

```go
type sessionAuthenticator struct {
    credentials Credentials
    headless    bool
    remoteURL   string // Chrome DevTools URL for Docker (e.g., "ws://localhost:9222")
    logger      *slog.Logger
    store       TokenStore
}
```

### 3. Modify createBrowserContext() to detect and use remote Chrome

```go
func (s *sessionAuthenticator) createBrowserContext() (context.Context, context.CancelFunc) {
    var allocCtx context.Context
    var allocCancel context.CancelFunc

    if s.remoteURL != "" {
        // Connect to existing Chrome instance (Docker with chromedp/headless-shell)
        s.logger.Debug("connecting to remote Chrome", "url", s.remoteURL)
        allocCtx, allocCancel = chromedp.NewRemoteAllocator(context.Background(), s.remoteURL)
    } else {
        // Launch new Chrome process (local development)
        opts := append(chromedp.DefaultExecAllocatorOptions[:],
            chromedp.Flag("headless", s.headless),
            chromedp.Flag("disable-gpu", true),
            chromedp.Flag("no-sandbox", true),
        )
        allocCtx, allocCancel = chromedp.NewExecAllocator(context.Background(), opts...)
    }

    ctx, ctxCancel := chromedp.NewContext(allocCtx)
    ctx, timeoutCancel := context.WithTimeout(ctx, authTimeout)

    return ctx, func() {
        timeoutCancel()
        ctxCancel()
        allocCancel()
    }
}
```

### 4. Update main.go to read environment variable

```go
chromeURL := os.Getenv("CHROME_DEVTOOLS_URL")

tokenSource := session.NewTokenSource(
    session.Credentials{Username: username, Password: password},
    session.WithHeadless(true),
    session.WithLogger(logger),
    session.WithTokenStore(tokenStore),
    session.WithRemoteURL(chromeURL),
)
```

### 5. Add environment variable to Dockerfile

```dockerfile
# Switch to non-root user
USER app

# Chrome DevTools URL for connecting to the headless-shell Chrome instance
ENV CHROME_DEVTOOLS_URL=ws://localhost:9222
```

## Why This Works

1. **chromedp/headless-shell** runs Chrome as a daemon, exposing DevTools Protocol on `ws://localhost:9222`
2. **NewRemoteAllocator** connects to an existing Chrome instance via WebSocket instead of launching one
3. **Environment variable** allows the same code to work in both environments:
   - Docker: `CHROME_DEVTOOLS_URL=ws://localhost:9222` → uses remote allocator
   - Local dev: env var not set → uses exec allocator (launches Chrome)

## Prevention

### When using chromedp with Docker

1. **Know your image type**:
   - `chromedp/headless-shell` = Chrome runs as service → use `NewRemoteAllocator`
   - Custom image with Chrome installed = Chrome as executable → use `NewExecAllocator`

2. **Always support both modes** for code that runs in Docker and locally:
   ```go
   if remoteURL != "" {
       allocCtx, _ = chromedp.NewRemoteAllocator(ctx, remoteURL)
   } else {
       allocCtx, _ = chromedp.NewExecAllocator(ctx, opts...)
   }
   ```

3. **Test in Docker early** - this class of bug only manifests in the container environment

### Environment Variable Pattern

Use `CHROME_DEVTOOLS_URL` (or similar) to signal remote Chrome mode. This is more flexible than auto-detection because:
- Explicit configuration is clearer
- Works for remote Chrome instances (not just localhost)
- Easy to debug ("is the env var set?")

## Files Changed

- `session/session.go` - Added `WithRemoteURL` option and modified `createBrowserContext()`
- `main.go` - Read `CHROME_DEVTOOLS_URL` and pass to session
- `Dockerfile` - Added `ENV CHROME_DEVTOOLS_URL=ws://localhost:9222`

## Related Issues

- [multi-stage-dockerfile-chromedp-20260121.md](../developer-experience/multi-stage-dockerfile-chromedp-20260121.md) - Original Dockerfile setup that this fix builds upon

## Verification

After deploying, logs should show:

```
level=DEBUG msg="connecting to remote Chrome" url=ws://localhost:9222
level=INFO msg="authenticating with TrainingPeaks via browser"
level=DEBUG msg="navigating to login page"
...
level=INFO msg="authentication successful" has_refresh_token=true expires_in=23h0m0s
```

Instead of the previous timeout error.
