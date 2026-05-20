---
module: Authentication
date: 2026-01-22
problem_type: performance_issue
component: authentication
symptoms:
  - "Chrome process running continuously consuming 100-200MB memory"
  - "Container memory usage high even when idle"
  - "Chrome only needed briefly for token refresh (~every 1 hour)"
root_cause: config_error
resolution_type: code_fix
severity: medium
tags: [chromedp, docker, memory-optimization, exec-allocator, on-demand, headless-shell]
---

# On-Demand Chrome Startup for Authentication

## Problem

Chrome was running continuously in Docker containers via `entrypoint.sh`, consuming 100-200MB of memory 24/7, but was only needed briefly during authentication token refresh (approximately once per hour).

## Environment

- Module: Authentication (session/session.go)
- Go Version: 1.24
- Docker Image: chromedp/headless-shell:stable
- Affected Component: Browser-based TrainingPeaks authentication
- Date: 2026-01-22

## Symptoms

- Chrome process (`/headless-shell/headless-shell`) always running in container
- Container consuming ~100-200MB memory even when idle
- Authentication only happens at startup and when token expires (~1 hour)
- ~23 hours of wasted memory-hours per day

## What Didn't Work

**Previous approach (Remote Allocator):** Used `chromedp.NewRemoteAllocator()` to connect to a pre-running Chrome instance started by `entrypoint.sh`.

- **Why it was suboptimal:** Required Chrome to run continuously as a background service, consuming memory even when not needed. The entrypoint script had to start Chrome, wait for it to be ready, then start the app.

## Root Cause Analysis

The original architecture used `NewRemoteAllocator` which connects to an **existing Chrome instance**. This required:

1. Chrome to be started before the Go application
2. A health check loop to wait for Chrome readiness
3. Chrome to run continuously in the background

However, authentication only occurs:
- Once at startup (if no cached token)
- Once per hour when token expires

This meant Chrome was idle 99%+ of the time but still consuming resources.

## Solution

Replace `NewRemoteAllocator` with `NewExecAllocator` using the `chromedp.ExecPath()` option to specify the Chrome binary location. This launches Chrome on-demand and terminates it automatically when the browser context is cancelled.

### 1. Add `WithChromePath` option to session package

```go
// WithChromePath sets the path to the Chrome executable.
// Use this in Docker with chromedp/headless-shell (e.g., "/headless-shell/headless-shell").
// If not set, chromedp will search standard locations automatically.
func WithChromePath(path string) Option {
    return func(s *sessionAuthenticator) {
        s.chromePath = path
    }
}
```

### 2. Update `createBrowserContext` to use exec allocator

```go
func (s *sessionAuthenticator) createBrowserContext() (context.Context, context.CancelFunc) {
    opts := append(chromedp.DefaultExecAllocatorOptions[:],
        chromedp.Flag("headless", s.headless),
        chromedp.Flag("disable-gpu", true),
        chromedp.Flag("no-sandbox", true),
        chromedp.Flag("disable-dev-shm-usage", true),
        // Memory optimization flags
        chromedp.Flag("disable-software-rasterizer", true),
        chromedp.Flag("disable-extensions", true),
        chromedp.Flag("disable-background-networking", true),
        chromedp.Flag("disable-sync", true),
        chromedp.Flag("disable-translate", true),
        chromedp.Flag("no-first-run", true),
        chromedp.Flag("safebrowsing-disable-auto-update", true),
    )

    if s.chromePath != "" {
        s.logger.Debug("using custom Chrome path", "path", s.chromePath)
        opts = append(opts, chromedp.ExecPath(s.chromePath))
    }

    allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
    ctx, ctxCancel := chromedp.NewContext(allocCtx)
    ctx, timeoutCancel := context.WithTimeout(ctx, authTimeout)

    return ctx, func() {
        timeoutCancel()
        ctxCancel()
        allocCancel()  // This terminates the Chrome process
    }
}
```

### 3. Update Dockerfile

```dockerfile
# Chrome binary path (picked up by CLI via env:"CHROME_PATH")
ENV CHROME_PATH=/headless-shell/headless-shell \
    HOST=0.0.0.0

# No need for entrypoint script - Chrome launches on-demand
CMD ["./trainingpeaks-mcp"]
```

### 4. Add CLI option

```go
var cli struct {
    // ... other options
    ChromePath string `env:"CHROME_PATH" help:"Path to Chrome executable for browser automation."`
}
```

## Why This Works

1. **chromedp.ExecPath()** tells the exec allocator where to find the Chrome binary
2. **NewExecAllocator** launches Chrome as a child process when needed
3. **Context cancellation** (via `allocCancel()`) terminates Chrome automatically
4. Chrome only runs during the ~5-15 second authentication window
5. Memory is freed immediately after authentication completes

## Benefits

| Metric | Before | After |
|--------|--------|-------|
| Idle memory | ~100-200MB | ~0MB |
| Chrome running time | 24/7 | ~5-15 seconds per auth |
| Container startup | Complex (Chrome + health check) | Simple (just app) |
| Chrome flags | In shell script | In Go code (single source of truth) |

## Prevention

### When to use Remote vs Exec Allocator

| Pattern | Use Case |
|---------|----------|
| **Remote Allocator** | High-frequency browser automation, shared Chrome pool |
| **Exec Allocator** | Infrequent browser tasks, on-demand automation |

### Best Practice

For applications that only use browser automation occasionally (like token refresh), prefer exec allocator with a custom path:

```go
if chromePath != "" {
    opts = append(opts, chromedp.ExecPath(chromePath))
}
allocCtx, cancel := chromedp.NewExecAllocator(ctx, opts...)
defer cancel()  // Terminates Chrome when done
```

## Files Changed

- `session/session.go` - Added `WithChromePath`, replaced remote allocator with exec allocator
- `main.go` - Added `ChromePath` CLI option
- `Dockerfile` - Changed `CHROME_DEVTOOLS_URL` to `CHROME_PATH`, simplified CMD
- `docker/entrypoint.sh` - Deleted (no longer needed)
- `AGENTS.md`, `README.md` - Updated CLI options documentation

## Related Issues

- [chromedp-remote-allocator-docker-20260122.md](../integration-issues/chromedp-remote-allocator-docker-20260122.md) - Previous approach (superseded by this solution)
- [multi-stage-dockerfile-chromedp-20260121.md](../developer-experience/multi-stage-dockerfile-chromedp-20260121.md) - Dockerfile setup

## Verification

After deploying, observe:

1. No Chrome process running when idle: `ps aux | grep headless`
2. Chrome launches during auth: logs show "using custom Chrome path"
3. Chrome terminates after auth: memory returns to baseline
4. Lower container memory usage overall
