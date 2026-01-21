---
module: Session
date: 2026-01-21
problem_type: developer_experience
component: authentication
symptoms:
  - "Browser automation runs on every server restart"
  - "5-10 second startup delay waiting for browser auth"
  - "Token lost when server process exits"
  - "oauth2.ReuseTokenSource only caches in memory"
root_cause: missing_feature
resolution_type: new_feature
severity: low
tags: [oauth2, token-cache, persistence, file-storage, developer-experience, golang]
---

# Persist OAuth2 Tokens Across Server Restarts

## Problem Description

The MCP server uses browser automation to authenticate with TrainingPeaks and capture OAuth2 tokens. While `oauth2.ReuseTokenSource` caches tokens in memory during runtime, tokens are lost when the server restarts, forcing browser authentication every time:

```
# Every restart:
time=2026-01-21T10:00:00 level=INFO msg="authenticating with TrainingPeaks via browser"
# ... 5-10 seconds of browser automation ...
```

This significantly impacted developer experience during development iterations.

## Investigation

### What We Analyzed

1. **Current flow**: `oauth2.ReuseTokenSource(nil, auth)` - the `nil` initial token means no cached token on startup
2. **Token lifetime**: TrainingPeaks tokens expire after ~23 hours
3. **Existing patterns**: Checked `docs/solutions/integration-issues/replace-custom-token-with-oauth2-20260121.md` for oauth2 patterns

### Options Considered

| Option | Pros | Cons |
|--------|------|------|
| File-based cache | Simple, portable | Token in plaintext |
| OS keychain | More secure | OS-specific, complex |
| Encrypted file | Secure | Need key management |
| Refresh token flow | No browser needed | Unknown API format |

**Decision**: Start with simple file-based cache. Tokens are already in memory; file adds persistence with proper permissions. Encryption can be added later if needed.

## Solution

### 1. Created TokenStore Interface and FileTokenStore

New file `session/store.go`:

```go
// TokenStore provides persistent storage for OAuth2 tokens.
type TokenStore interface {
    Load() (*oauth2.Token, error)
    Save(token *oauth2.Token) error
}

// FileTokenStore stores tokens in a JSON file.
type FileTokenStore struct {
    path string
}

func NewFileTokenStore(path string) *FileTokenStore {
    if path == "" {
        path = ".session.json"
    }
    return &FileTokenStore{path: path}
}

func (f *FileTokenStore) Save(token *oauth2.Token) error {
    data, err := json.MarshalIndent(token, "", "  ")
    if err != nil {
        return err
    }
    // Atomic write: write to temp file, then rename
    tmp := f.path + ".tmp"
    if err := os.WriteFile(tmp, data, 0600); err != nil {
        return err
    }
    return os.Rename(tmp, f.path)
}
```

Key design decisions:
- **Atomic writes**: Temp file + rename prevents corruption on crash
- **0600 permissions**: Only owner can read/write
- **Default path**: `.session.json` in current working directory

### 2. Added WithTokenStore Option

```go
func WithTokenStore(store TokenStore) Option {
    return func(s *sessionAuthenticator) {
        s.store = store
    }
}
```

### 3. Load on Startup, Save After Auth

In `NewTokenSource`:

```go
// Load cached token from disk if available
var initialToken *oauth2.Token
if auth.store != nil {
    if t, err := auth.store.Load(); err == nil && t.AccessToken != "" {
        initialToken = t
        auth.logger.Info("loaded cached token",
            "expires_in", time.Until(t.Expiry).Round(time.Minute),
            "has_refresh_token", t.RefreshToken != "")
    }
}

return oauth2.ReuseTokenSource(initialToken, auth)
```

In `Token()`:

```go
// Save token to disk if store is configured
if s.store != nil {
    if err := s.store.Save(token); err != nil {
        s.logger.Warn("failed to save token to disk", "error", err)
    }
}
```

### 4. Updated main.go

```go
// Create token store for persistence
tokenStore := session.NewFileTokenStore("")

tokenSource := session.NewTokenSource(
    session.Credentials{Username: username, Password: password},
    session.WithHeadless(true),
    session.WithLogger(logger),
    session.WithTokenStore(tokenStore),
)
```

### 5. Added to .gitignore

```
/.session.json*
```

## Startup Behavior After Fix

| Scenario | Time | Browser? |
|----------|------|----------|
| Valid cached token | ~1ms | No |
| Expired token | ~5-10s | Yes |
| No cache file | ~5-10s | Yes |

```
# First run (no cache):
time=2026-01-21T10:00:00 level=INFO msg="authenticating with TrainingPeaks via browser"

# Subsequent runs (with cache):
time=2026-01-21T10:05:00 level=INFO msg="loaded cached token" expires_in=22h55m has_refresh_token=true
```

## Why This Works

1. **Leverages oauth2.ReuseTokenSource**: Passes cached token as `initialToken` parameter
2. **No custom caching logic**: oauth2 package handles validity checking
3. **Graceful degradation**: If file doesn't exist or is corrupt, falls back to browser auth
4. **Non-blocking saves**: Save errors are logged but don't fail authentication

## Prevention / Best Practices

### Security Considerations

- Token file uses `0600` permissions (owner read/write only)
- Added to `.gitignore` to prevent accidental commits
- Atomic writes prevent partial token exposure

### Future Enhancements

1. **Refresh token support**: Use captured refresh token to get new access tokens without browser
2. **Encrypted storage**: Add passphrase-based encryption for production deployments
3. **`ReuseTokenSourceWithExpiry`**: Proactively refresh tokens before expiry

### Pattern: TokenStore Interface

The `TokenStore` interface allows swapping implementations:

```go
// For testing
type MemoryTokenStore struct { token *oauth2.Token }

// For production with encryption
type EncryptedFileTokenStore struct { path, passphrase string }

// For distributed systems
type RedisTokenStore struct { client *redis.Client }
```

## Files Changed

- `session/store.go` (new) - TokenStore interface and FileTokenStore
- `session/session.go` - Added WithTokenStore, load on startup, save after auth
- `main.go` - Create and pass FileTokenStore
- `.gitignore` - Added `.session.json*` pattern

## Related Issues

- [replace-custom-token-with-oauth2-20260121.md](../integration-issues/replace-custom-token-with-oauth2-20260121.md) - oauth2.ReuseTokenSource pattern
- [mcp-bearer-token-authentication-20260121.md](../security-issues/mcp-bearer-token-authentication-20260121.md) - Related security patterns

## Verification

```bash
# Build passes
go build ./...

# First run - browser auth, creates .session.json
go run .

# Second run - loads from cache, no browser
go run .
# Look for: level=INFO msg="loaded cached token"
```
