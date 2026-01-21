---
module: Authentication
date: 2026-01-21
problem_type: integration_issue
component: auth
symptoms:
  - "ChatGPT MCP connector requires OAuth 2.0 with PKCE"
  - "Static AUTH_TOKEN not compatible with ChatGPT's OAuth flow"
  - "OIDC discovery endpoint OPTIONS requests return 405"
  - "Client expects /.well-known/oauth-authorization-server but go-oidc serves /.well-known/openid-configuration"
root_cause: missing_feature
resolution_type: code_fix
severity: high
tags: [oauth2, oidc, pkce, chatgpt, cors, go-oidc, mcp, authentication]
---

# OAuth 2.0 OIDC Integration for ChatGPT MCP

## Problem Description

ChatGPT's MCP connector requires OAuth 2.0 authentication with:
- Authorization Code Grant with PKCE (RFC 7636)
- Authorization Server Metadata discovery (RFC 8414)
- Protected Resource Metadata (RFC 9728)

The existing static `AUTH_TOKEN` authentication was incompatible.

## Investigation

### Requirements Analysis

1. **ChatGPT OAuth Flow:**
   - Discovers server via `/.well-known/oauth-protected-resource`
   - Fetches authorization server metadata
   - Initiates Authorization Code + PKCE flow
   - Exchanges code for tokens
   - Calls MCP endpoint with Bearer token

2. **Library Selection:**
   - `luikyv/go-oidc` chosen over `go-oauth2/oauth2` for:
     - Built-in PKCE support
     - OIDC Discovery endpoint
     - Static client registration (no DCR needed)
     - JWT access tokens

3. **CORS Issue:**
   - MCP client sends OPTIONS preflight requests
   - go-oidc handler returns 405 (Method Not Allowed)
   - Need CORS middleware for OIDC endpoints

4. **Endpoint Mismatch:**
   - Some clients expect `/.well-known/oauth-authorization-server` (RFC 8414)
   - go-oidc only serves `/.well-known/openid-configuration` (OIDC Discovery)

## Root Cause

1. **Missing OAuth server:** No OAuth 2.0 Authorization Server implementation
2. **No CORS support:** go-oidc doesn't handle OPTIONS preflight requests
3. **Endpoint path difference:** RFC 8414 vs OIDC Discovery path mismatch

## Solution

### 1. Add Dependencies

```bash
go get github.com/luikyv/go-oidc
go get github.com/rs/cors
```

### 2. Create oauth/oauth.go

Thin wrapper around go-oidc with pre-registered static client:

```go
package oauth

import (
    "context"
    "crypto/rsa"
    "errors"
    "net/http"
    "time"

    "github.com/luikyv/go-oidc/pkg/goidc"
    "github.com/luikyv/go-oidc/pkg/provider"
)

// config holds provider configuration.
type config struct {
    clientID     string
    redirectURIs []string
}

// Option configures the Provider.
type Option func(*config)

// WithStaticClient configures a pre-registered OAuth client.
func WithStaticClient(clientID string, redirectURIs []string) Option {
    return func(c *config) {
        c.clientID = clientID
        c.redirectURIs = redirectURIs
    }
}

// NewProvider creates an OIDC provider with a pre-registered static client.
// DCR is DISABLED - only the pre-registered client can authenticate.
func NewProvider(issuer string, privateKey *rsa.PrivateKey, opts ...Option) (*Provider, error) {
    cfg := &config{}
    for _, opt := range opts {
        opt(cfg)
    }

    if cfg.clientID == "" || len(cfg.redirectURIs) == 0 {
        return nil, errors.New("client ID and redirect URIs required")
    }

    // JWK for signing tokens
    jwkFunc := func(ctx context.Context) (goidc.JSONWebKeySet, error) {
        return goidc.JSONWebKeySet{
            Keys: []goidc.JSONWebKey{{
                Key:       privateKey,
                KeyID:     "mcp-key-1",
                Algorithm: "RS256",
            }},
        }, nil
    }

    // Single-user auto-approve policy
    policy := goidc.NewPolicy(
        "single_user_policy",
        func(r *http.Request, client *goidc.Client, as *goidc.AuthnSession) bool {
            return true
        },
        func(w http.ResponseWriter, r *http.Request, as *goidc.AuthnSession) (goidc.Status, error) {
            as.Subject = "owner" // Single user
            return goidc.StatusSuccess, nil
        },
    )

    // Pre-registered client (PKCE-only, no secret)
    staticClient := &goidc.Client{
        ID: cfg.clientID,
        ClientMeta: goidc.ClientMeta{
            RedirectURIs:     cfg.redirectURIs,
            GrantTypes:       []goidc.GrantType{goidc.GrantAuthorizationCode},
            ResponseTypes:    []goidc.ResponseType{goidc.ResponseTypeCode},
            ScopeIDs:         "openid",
            TokenAuthnMethod: goidc.ClientAuthnNone, // PKCE-only
        },
    }

    p, err := provider.New(
        goidc.ProfileOpenID,
        issuer,
        jwkFunc,
        provider.WithAuthorizationCodeGrant(),
        provider.WithPKCERequired(goidc.CodeChallengeMethodSHA256),
        provider.WithStaticClient(staticClient),
        provider.WithPolicies(policy),
        provider.WithScopes(goidc.ScopeOpenID),
    )
    if err != nil {
        return nil, err
    }

    return &Provider{Provider: p}, nil
}

// ValidateToken validates an access token.
func (p *Provider) ValidateToken(ctx context.Context, token string) (*TokenInfo, error) {
    info, err := p.TokenInfo(ctx, token)
    if err != nil {
        return nil, err
    }
    if !info.IsActive {
        return nil, goidc.NewError(goidc.ErrorCodeAccessDenied, "token is not active")
    }
    return &TokenInfo{
        Subject:    info.Subject,
        Expiration: time.Unix(int64(info.ExpiresAtTimestamp), 0),
        Scopes:     info.Scopes,
    }, nil
}
```

### 3. Update server/server.go with CORS

Add `rs/cors` middleware for OIDC endpoints:

```go
import "github.com/rs/cors"

func NewServer(mcpServer *gomcp.Server, tokenValidator TokenValidator, oidcHandler http.Handler, opts ...Option) *Server {
    // ... config setup ...

    mux := http.NewServeMux()
    mux.Handle("/mcp", authMiddleware(mcpHandler))
    mux.Handle("/.well-known/oauth-protected-resource", protectedResourceMetadataHandler(cfg.appURL))

    // CORS handler for OIDC endpoints
    corsHandler := cors.AllowAll().Handler(oidcHandler)

    // Mount OIDC handler with CORS support
    mux.Handle("/", corsHandler)

    // ...
}
```

### 4. Update main.go

```go
// ChatGPT's fixed redirect URIs for OAuth
var chatGPTRedirectURIs = []string{
    "https://chatgpt.com/aip/g/g-a-callback/oauth/callback",
    "https://platform.openai.com/apps-manage/oauth",
}

func main() {
    // ...
    clientID := os.Getenv("OAUTH_CLIENT_ID")
    appURL := os.Getenv("APP_URL")

    // Generate RSA key for JWT signing
    privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
    if err != nil {
        logger.Error("failed to generate signing key", "error", err)
        os.Exit(1)
    }

    // Application URL (defaults to http://host:port)
    if appURL == "" {
        appURL = fmt.Sprintf("http://%s", addr)
    }

    // Create OIDC provider with pre-registered ChatGPT client
    oidcProvider, err := oauth.NewProvider(appURL, privateKey,
        oauth.WithStaticClient(clientID, chatGPTRedirectURIs),
    )
    if err != nil {
        logger.Error("failed to create OIDC provider", "error", err)
        os.Exit(1)
    }

    srv := server.NewServer(mcpServer, oidcProvider, oidcProvider.Handler(),
        server.WithAddr(addr),
        server.WithAppURL(appURL),
    )
}
```

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `TP_USERNAME` | Yes | TrainingPeaks username |
| `TP_PASSWORD` | Yes | TrainingPeaks password |
| `OAUTH_CLIENT_ID` | Yes | Pre-registered OAuth client ID (configure in ChatGPT) |
| `APP_URL` | No | Public URL (defaults to `http://host:port`) |

**Removed:** `AUTH_TOKEN` - replaced by OAuth 2.0

## Endpoints

| Endpoint | Description |
|----------|-------------|
| `/mcp` | MCP protocol (requires Bearer token) |
| `/.well-known/oauth-protected-resource` | RFC 9728 Protected Resource Metadata |
| `/.well-known/openid-configuration` | OIDC Discovery |
| `/.well-known/jwks.json` | JSON Web Key Set |
| `/authorize` | OAuth Authorization endpoint |
| `/token` | OAuth Token endpoint |

## Key Decisions

### 1. Pre-registered Client (No DCR)

Instead of Dynamic Client Registration, we use a pre-registered static client:
- Security: Only known client can authenticate
- Simplicity: No `/register` endpoint exposed
- ChatGPT: Client ID configured in MCP connector settings

### 2. PKCE Only (No Client Secret)

Public clients with PKCE don't need a client secret:
- `TokenAuthnMethod: goidc.ClientAuthnNone`
- S256 challenge method required
- Simpler configuration

### 3. Single-User Auto-Approve

For single-user mode, authorization is auto-approved:
- No login UI needed
- Policy always returns `StatusSuccess`
- Subject set to "owner"

### 4. APP_URL for Issuer

Single environment variable for all URL derivation:
- OAuth issuer URL
- Protected Resource Metadata
- No request header sniffing (cleaner, more predictable)

## CORS Fix

The go-oidc library doesn't handle OPTIONS preflight requests. Solution:

```go
// Before: 405 on OPTIONS
mux.Handle("/", oidcHandler)

// After: 200 on OPTIONS with CORS headers
corsHandler := cors.AllowAll().Handler(oidcHandler)
mux.Handle("/", corsHandler)
```

## Prevention

### When Adding OAuth to MCP Servers

1. **Check client requirements** - ChatGPT needs PKCE, discovery endpoints
2. **Use established libraries** - `luikyv/go-oidc` for Go OIDC servers
3. **Add CORS from the start** - Browser clients need preflight support
4. **Test with actual client** - OAuth flows have many edge cases
5. **Single URL config** - Avoid deriving URLs from request headers

### OAuth Library Selection Criteria

| Feature | luikyv/go-oidc | go-oauth2/oauth2 |
|---------|----------------|------------------|
| PKCE | Built-in | Manual |
| Discovery | Built-in | Manual |
| Static clients | `WithStaticClient` | Manual |
| JWT tokens | Built-in | Manual |

## Files Changed

- `go.mod` - Added `github.com/luikyv/go-oidc`, `github.com/rs/cors`
- `oauth/oauth.go` - New OIDC provider wrapper
- `server/server.go` - TokenValidator interface, CORS middleware, APP_URL option
- `main.go` - OAUTH_CLIENT_ID, APP_URL, RSA key generation, OIDC provider init
- `AGENTS.md` - Updated documentation

## Verification

```bash
# Build passes
go build .

# Tests pass
go test ./...

# Discovery endpoint works
curl http://localhost:8080/.well-known/openid-configuration

# Protected resource metadata works
curl http://localhost:8080/.well-known/oauth-protected-resource

# CORS preflight works
curl -X OPTIONS http://localhost:8080/.well-known/openid-configuration \
  -H "Origin: https://chatgpt.com" -v
# Should return 200 with Access-Control-Allow-Origin header
```
