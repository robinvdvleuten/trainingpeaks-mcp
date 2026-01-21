---
module: Authentication
date: 2026-01-21
problem_type: integration_issue
component: auth
symptoms:
  - "auth package imports api package creating awkward dependency"
  - "Custom Token and TokenSource types duplicate standard functionality"
  - "Circular-like dependency: auth needs api.Token, but auth is used by api"
  - "Manual token caching reimplements oauth2.ReuseTokenSource"
root_cause: design_issue
resolution_type: refactor
severity: low
tags: [oauth2, authentication, token, dependency, refactor, golang, ReuseTokenSource]
---

# Replace Custom Token/TokenSource with golang.org/x/oauth2

## Problem Description

The `auth` package was importing the `api` package to use `api.Token` and `api.TokenSource` types:

```
auth/session.go:
import "github.com/robinvdvleuten/trainingpeaks-mcp/api"

func (s *SessionSource) Token() (*api.Token, error)
```

This created an awkward dependency where:
- `auth` imports `api` (for Token type)
- `api` uses `auth.SessionSource` (as a TokenSource)

While not a true circular dependency, it couples packages that should be independent.

## Investigation

### What We Analyzed

1. **Dependency graph before:**
   ```
   auth → api (imports api.Token)
   main → api (uses api.Client)
   main → auth (uses auth.SessionSource)
   ```

2. **How other Go clients handle OAuth2:**
   - Standard library uses `golang.org/x/oauth2` 
   - Built-in `TokenSource` interface with auto-refresh support
   - `oauth2.StaticTokenSource` for static tokens
   - `ReuseTokenSource` and `ReuseTokenSourceWithExpiry` for caching

3. **Field mapping between types:**
   | Field | api.Token | oauth2.Token |
   |-------|-----------|--------------|
   | Access token | `AccessToken` | `AccessToken` |
   | Refresh token | `RefreshToken` | `RefreshToken` |
   | Expiry | `ExpiresAt` | `Expiry` |

## Root Cause

Design decision to create custom types when a standard library solution exists. The `golang.org/x/oauth2` package provides:
- Standard `Token` struct
- Standard `TokenSource` interface
- Built-in helpers (`StaticTokenSource`, `ReuseTokenSource`)
- Thread-safety requirements documented

## Solution

### 1. Add oauth2 dependency

```bash
go get golang.org/x/oauth2
```

### 2. Refactor auth/session.go to use oauth2.ReuseTokenSource

The idiomatic oauth2 pattern separates authentication from caching:

1. **Authenticator** - always authenticates when `Token()` is called
2. **ReuseTokenSource** - standard wrapper that caches tokens

**Before (manual caching):**

```go
type SessionSource struct {
    credentials Credentials
    mu          sync.Mutex    // manual locking
    token       *oauth2.Token // manual caching
}

func (s *SessionSource) Token() (*oauth2.Token, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if s.token != nil && s.token.Valid() {
        return s.token, nil  // manual cache check
    }
    token, err := s.authenticate()
    s.token = token  // manual cache store
    return token, nil
}
```

**After (using ReuseTokenSource):**

```go
// sessionAuthenticator - unexported, always authenticates (no caching)
type sessionAuthenticator struct {
    credentials Credentials
    headless    bool
    logger      *slog.Logger
}

// Token always authenticates - caching handled by ReuseTokenSource
func (s *sessionAuthenticator) Token() (*oauth2.Token, error) {
    s.logger.Info("authenticating with TrainingPeaks")
    return s.authenticate()
}

// NewTokenSource returns oauth2.ReuseTokenSource wrapping the authenticator
func NewTokenSource(credentials Credentials, opts ...Option) oauth2.TokenSource {
    auth := &sessionAuthenticator{
        credentials: credentials,
        headless:    true,
        logger:      slog.Default(),
    }
    for _, opt := range opts {
        opt(auth)
    }
    return oauth2.ReuseTokenSource(nil, auth)
}
```

**Token construction (note field name change):**

```go
// ExpiresAt → Expiry
return &oauth2.Token{
    AccessToken:  accessToken,
    RefreshToken: refreshToken,
    Expiry:       time.Now().Add(tokenExpiry),
}, nil
```

### 3. Remove from api/types.go

Delete the custom Token and TokenSource:

```go
// DELETE THESE
type Token struct {
    AccessToken  string    `json:"accessToken"`
    RefreshToken string    `json:"refreshToken,omitempty"`
    ExpiresAt    time.Time `json:"expiresAt,omitempty"`
}

type TokenSource interface {
    Token() (*Token, error)
}
```

### 4. Update api/option.go

```go
import "golang.org/x/oauth2"

type config struct {
    tokenSource oauth2.TokenSource  // was: TokenSource
}

func WithTokenSource(ts oauth2.TokenSource) Option {
    return func(c *config) { c.tokenSource = ts }
}

func WithToken(token *oauth2.Token) Option {
    return func(c *config) { c.tokenSource = oauth2.StaticTokenSource(token) }
}

// DELETE custom StaticTokenSource - use oauth2.StaticTokenSource instead
```

### 5. Update api/http.go

```go
import "golang.org/x/oauth2"

type httpClient struct {
    tokenSource oauth2.TokenSource  // was: TokenSource
}
```

### 6. Update tests

```go
import "golang.org/x/oauth2"

client, err := NewClient(
    WithToken(&oauth2.Token{
        AccessToken: "test-token",
    }),
    WithBaseURL(server.URL),
)
```

### 7. Update main.go

```go
// Before
tokenSource := auth.NewSessionSource(
    auth.Credentials{Username: username, Password: password},
    auth.WithHeadless(true),
    auth.WithLogger(logger),
)

// After - returns oauth2.TokenSource (ReuseTokenSource internally)
tokenSource := auth.NewTokenSource(
    auth.Credentials{Username: username, Password: password},
    auth.WithHeadless(true),
    auth.WithLogger(logger),
)

// Warm token cache and validate credentials at startup
if _, err := tokenSource.Token(); err != nil {
    logger.Error("authentication failed", "error", err)
    os.Exit(1)
}
```

## Dependency Graph After

```
golang.org/x/oauth2  (external, standard)
        ↑
   ┌────┴────┐
   │         │
  auth      api
   │         │
   └────┬────┘
        │
      main
```

Both `auth` and `api` depend on the external standard library, not on each other.

## Key Behavior Change

**Zero Expiry handling differs:**

```go
// api.Token (custom): zero = expired
if s.token.ExpiresAt.IsZero() { return true }  // expired

// oauth2.Token: zero = never expires (always valid)
if t.Expiry.IsZero() { return true }  // valid
```

This is actually better - tokens without explicit expiry should be treated as valid until they fail.

## Prevention

### When to Use Standard Library Types

1. **Authentication tokens** → `golang.org/x/oauth2`
2. **HTTP clients** → `net/http`
3. **Context** → `context.Context`
4. **Logging** → `log/slog`

### oauth2.ReuseTokenSource Pattern

The idiomatic pattern for token caching in Go:

```go
// 1. Create an authenticator that always fetches fresh tokens
type myAuthenticator struct { ... }
func (a *myAuthenticator) Token() (*oauth2.Token, error) {
    return a.fetchFreshToken()  // always authenticates
}

// 2. Wrap with ReuseTokenSource for caching
func NewTokenSource(...) oauth2.TokenSource {
    auth := &myAuthenticator{...}
    return oauth2.ReuseTokenSource(nil, auth)
}

// 3. Warm cache at startup (validates credentials early)
if _, err := tokenSource.Token(); err != nil {
    log.Fatal("authentication failed:", err)
}
```

Benefits:
- Battle-tested caching logic
- Thread-safe by default
- Clear separation: authenticator vs cache
- Returns standard `oauth2.TokenSource` interface

### Signs You Should Refactor

- Package A imports package B only for a type definition
- You've reimplemented standard library functionality
- Your custom type has fewer features than the standard equivalent
- You have manual mutex + token field for caching (use ReuseTokenSource)

### Future OAuth2 Flows

With oauth2 integrated, adding standard flows is trivial:

```go
// Client credentials flow (if TrainingPeaks ever provides it)
import "golang.org/x/oauth2/clientcredentials"

conf := &clientcredentials.Config{
    ClientID:     "your-client-id",
    ClientSecret: "your-client-secret",
    TokenURL:     "https://tpapi.trainingpeaks.com/oauth/token",
}

client, _ := api.NewClient(
    api.WithTokenSource(conf.TokenSource(ctx)),
)
```

## LOC Impact

| Change | Lines |
|--------|-------|
| Remove `Token` struct from api/types.go | -6 |
| Remove `TokenSource` interface from api/types.go | -4 |
| Remove custom `StaticTokenSource` from api/option.go | -7 |
| Remove manual caching (mutex, token field, isExpired) | -14 |
| **Net reduction** | **~31 LOC** |

## Files Changed

- `go.mod` - Added `golang.org/x/oauth2 v0.34.0`
- `auth/session.go`:
  - `SessionSource` → `sessionAuthenticator` (unexported)
  - `SessionOption` → `Option`
  - `NewSessionSource` → `NewTokenSource` (returns `oauth2.TokenSource`)
  - Removed manual caching, uses `oauth2.ReuseTokenSource`
- `api/types.go` - Removed `Token` and `TokenSource`
- `api/option.go` - Use `oauth2.TokenSource` and `oauth2.StaticTokenSource`
- `api/http.go` - Use `oauth2.TokenSource`
- `api/api_test.go` - Use `oauth2.Token` in tests
- `main.go` - Use `auth.NewTokenSource`, warm cache at startup

## Verification

```bash
# Build passes
go build ./...

# Tests pass
go test ./...

# auth no longer imports api
grep -r "trainingpeaks-mcp/api" auth/
# (no output = success)
```
